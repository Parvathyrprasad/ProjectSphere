package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/project"
	"github.com/projectsphere/backend/ent/projectmember"
	"github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/user"
)

var (
	ErrProjectMemberProjectNotFound = errors.New("project not found")

	ErrProjectMemberUserNotFound = errors.New(
		"active team member not found in organization",
	)

	ErrProjectMemberAlreadyExists = errors.New(
		"user is already a member of this project",
	)

	ErrProjectMemberNotFound = errors.New(
		"project membership not found",
	)

	ErrProjectMemberAccessDenied = errors.New(
		"you cannot manage members of this project",
	)

	ErrProjectMemberCannotRemoveManager = errors.New(
		"the project manager cannot be removed from the project",
	)

	ErrProjectMemberHasAssignedTasks = errors.New(
		"this member has assigned tasks; reassign them before removing the member",
	)
)

type ProjectMemberRepository struct {
	client *ent.Client
}

func NewProjectMemberRepository(
	client *ent.Client,
) *ProjectMemberRepository {
	return &ProjectMemberRepository{
		client: client,
	}
}

func validateProjectMemberAccess(
	projectRecord *ent.Project,
	actor *ent.User,
	actorID uuid.UUID,
) error {
	if projectRecord == nil || actor == nil || !actor.IsActive {
		return ErrProjectMemberAccessDenied
	}

	switch actor.Role {
	case user.Role("ORG_ADMIN"):
		return nil

	case user.Role("PROJECT_MANAGER"):
		if projectRecord.ManagerID == actorID {
			return nil
		}
	}

	return ErrProjectMemberAccessDenied
}

func (r *ProjectMemberRepository) getAuthorizedProject(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	projectID uuid.UUID,
) (*ent.Project, error) {
	if r.client == nil {
		return nil, fmt.Errorf("project member repository has no database client")
	}

	if tenantID == uuid.Nil ||
		actorID == uuid.Nil ||
		projectID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant, actor and project IDs are required")
	}

	projectRecord, err := r.client.Project.Query().
		Where(
			project.ID(projectID),
			project.TenantIDEQ(tenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrProjectMemberProjectNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("getting project for membership: %w", err)
	}

	actor, err := r.client.User.Query().
		Where(
			user.ID(actorID),
			user.TenantIDEQ(tenantID),
			user.IsActive(true),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrProjectMemberAccessDenied
	}

	if err != nil {
		return nil, fmt.Errorf("validating project membership actor: %w", err)
	}

	if err := validateProjectMemberAccess(
		projectRecord,
		actor,
		actorID,
	); err != nil {
		return nil, err
	}

	return projectRecord, nil
}

func (r *ProjectMemberRepository) List(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	projectID uuid.UUID,
) ([]*ent.ProjectMember, error) {
	if _, err := r.getAuthorizedProject(
		ctx,
		tenantID,
		actorID,
		projectID,
	); err != nil {
		return nil, err
	}

	members, err := r.client.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
		).
		WithUser().
		All(ctx)

	if err != nil {
		return nil, fmt.Errorf("listing project members: %w", err)
	}

	return members, nil
}

func (r *ProjectMemberRepository) AvailableUsers(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	projectID uuid.UUID,
) ([]*ent.User, error) {
	if _, err := r.getAuthorizedProject(
		ctx,
		tenantID,
		actorID,
		projectID,
	); err != nil {
		return nil, err
	}

	existingMembers, err := r.client.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
		).
		All(ctx)

	if err != nil {
		return nil, fmt.Errorf("getting existing project members: %w", err)
	}

	existingUserIDs := make(map[uuid.UUID]struct{}, len(existingMembers))

	for _, member := range existingMembers {
		existingUserIDs[member.UserID] = struct{}{}
	}

	teamMembers, err := r.client.User.Query().
		Where(
			user.TenantIDEQ(tenantID),
			user.IsActive(true),
			user.RoleEQ(user.Role("TEAM_MEMBER")),
		).
		All(ctx)

	if err != nil {
		return nil, fmt.Errorf("getting available team members: %w", err)
	}

	available := make([]*ent.User, 0, len(teamMembers))

	for _, member := range teamMembers {
		if _, exists := existingUserIDs[member.ID]; exists {
			continue
		}

		available = append(available, member)
	}

	return available, nil
}

func (r *ProjectMemberRepository) Add(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	projectID uuid.UUID,
	userID uuid.UUID,
) error {
	if r.client == nil {
		return fmt.Errorf("project member repository has no database client")
	}

	if tenantID == uuid.Nil ||
		actorID == uuid.Nil ||
		projectID == uuid.Nil ||
		userID == uuid.Nil {
		return fmt.Errorf("valid tenant, actor, project and user IDs are required")
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting project membership transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	projectRecord, err := tx.Project.Query().
		Where(
			project.ID(projectID),
			project.TenantIDEQ(tenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrProjectMemberProjectNotFound
	}

	if err != nil {
		return fmt.Errorf("getting project for membership: %w", err)
	}

	actor, err := tx.User.Query().
		Where(
			user.ID(actorID),
			user.TenantIDEQ(tenantID),
			user.IsActive(true),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrProjectMemberAccessDenied
	}

	if err != nil {
		return fmt.Errorf("validating membership actor: %w", err)
	}

	if err := validateProjectMemberAccess(
		projectRecord,
		actor,
		actorID,
	); err != nil {
		return err
	}

	targetUser, err := tx.User.Query().
		Where(
			user.ID(userID),
			user.TenantIDEQ(tenantID),
			user.IsActive(true),
			user.RoleEQ(user.Role("TEAM_MEMBER")),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrProjectMemberUserNotFound
	}

	if err != nil {
		return fmt.Errorf("validating selected team member: %w", err)
	}

	exists, err := tx.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.UserIDEQ(userID),
		).
		Exist(ctx)

	if err != nil {
		return fmt.Errorf("checking existing project membership: %w", err)
	}

	if exists {
		return ErrProjectMemberAlreadyExists
	}

	createdMember, err := tx.ProjectMember.Create().
		SetTenantID(tenantID).
		SetProjectID(projectID).
		SetUserID(userID).
		SetRoleInProject("MEMBER").
		Save(ctx)

	if err != nil {
		return fmt.Errorf("creating project membership: %w", err)
	}

	_, err = tx.AuditLog.Create().
		SetTenantID(tenantID).
		SetActorID(actorID).
		SetAction("project_member_added").
		SetEntityType("project_member").
		SetEntityID(createdMember.ID.String()).
		SetMetadata(map[string]interface{}{
			"project_id":   projectID.String(),
			"user_id":      userID.String(),
			"user_name":    targetUser.FullName,
			"project_name": projectRecord.Name,
		}).
		Save(ctx)

	if err != nil {
		return fmt.Errorf("creating project member audit log: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing project membership: %w", err)
	}

	return nil
}

func (r *ProjectMemberRepository) Remove(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	projectID uuid.UUID,
	userID uuid.UUID,
) error {
	if r.client == nil {
		return fmt.Errorf("project member repository has no database client")
	}

	if tenantID == uuid.Nil ||
		actorID == uuid.Nil ||
		projectID == uuid.Nil ||
		userID == uuid.Nil {
		return fmt.Errorf("valid tenant, actor, project and user IDs are required")
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting membership removal transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	projectRecord, err := tx.Project.Query().
		Where(
			project.ID(projectID),
			project.TenantIDEQ(tenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrProjectMemberProjectNotFound
	}

	if err != nil {
		return fmt.Errorf("getting project for membership removal: %w", err)
	}

	actor, err := tx.User.Query().
		Where(
			user.ID(actorID),
			user.TenantIDEQ(tenantID),
			user.IsActive(true),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrProjectMemberAccessDenied
	}

	if err != nil {
		return fmt.Errorf("validating membership actor: %w", err)
	}

	if err := validateProjectMemberAccess(
		projectRecord,
		actor,
		actorID,
	); err != nil {
		return err
	}

	if projectRecord.ManagerID == userID {
		return ErrProjectMemberCannotRemoveManager
	}

	existingMember, err := tx.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.UserIDEQ(userID),
		).
		WithUser().
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrProjectMemberNotFound
	}

	if err != nil {
		return fmt.Errorf("getting project membership: %w", err)
	}

	hasAssignedTasks, err := tx.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.ProjectIDEQ(projectID),
			task.AssigneeIDEQ(userID),
		).
		Exist(ctx)

	if err != nil {
		return fmt.Errorf("checking member's assigned tasks: %w", err)
	}

	if hasAssignedTasks {
		return ErrProjectMemberHasAssignedTasks
	}

	metadata := map[string]interface{}{
		"project_id": projectID.String(),
		"user_id":    userID.String(),
	}

	if existingMember.Edges.User != nil {
		metadata["user_name"] = existingMember.Edges.User.FullName
	}

	_, err = tx.AuditLog.Create().
		SetTenantID(tenantID).
		SetActorID(actorID).
		SetAction("project_member_removed").
		SetEntityType("project_member").
		SetEntityID(existingMember.ID.String()).
		SetMetadata(metadata).
		Save(ctx)

	if err != nil {
		return fmt.Errorf("creating project member removal audit log: %w", err)
	}

	_, err = tx.ProjectMember.Delete().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.UserIDEQ(userID),
		).
		Exec(ctx)

	if err != nil {
		return fmt.Errorf("removing project membership: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing project membership removal: %w", err)
	}

	return nil
}