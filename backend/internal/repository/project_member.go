package repository

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	projectmodel "github.com/projectsphere/backend/ent/project"
	projectmembermodel "github.com/projectsphere/backend/ent/projectmember"
	taskmodel "github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/user"
)

var (
	ErrProjectMemberAlreadyExists = errors.New(
		"user is already a member of this project",
	)

	ErrProjectMemberNotFound = errors.New(
		"project membership not found",
	)

	ErrProjectMemberUserNotFound = errors.New(
		"active user not found in tenant",
	)

	ErrProjectMemberHasAssignedTasks = errors.New(
		"member still has tasks assigned to them",
	)
)

// ProjectMemberCreateParams contains the information required
// to add a member to a project.
type ProjectMemberCreateParams struct {
	TenantID  uuid.UUID
	ActorID   uuid.UUID
	ProjectID uuid.UUID
	UserID    uuid.UUID
}

// ProjectMemberDeleteParams contains the information required
// to remove a member from a project.
type ProjectMemberDeleteParams struct {
	TenantID  uuid.UUID
	ActorID   uuid.UUID
	ProjectID uuid.UUID
	UserID    uuid.UUID
}

// ListMembers returns members of a project within the given tenant.
func (r *ProjectRepository) ListMembers(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
) ([]*ent.ProjectMember, error) {
	if r.client == nil {
		return nil, fmt.Errorf("project repository has no database client")
	}

	if tenantID == uuid.Nil || projectID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant and project IDs are required")
	}

	// Confirm that the project belongs to this tenant.
	_, err := r.client.Project.Query().
		Where(
			projectmodel.ID(projectID),
			projectmodel.TenantIDEQ(tenantID),
		).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting tenant project: %w", err)
	}

	members, err := r.client.ProjectMember.Query().
		Where(
			projectmembermodel.TenantIDEQ(tenantID),
			projectmembermodel.ProjectIDEQ(projectID),
		).
		WithUser().
		Order(projectmembermodel.ByJoinedAt(sql.OrderAsc())).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing project members: %w", err)
	}

	return members, nil
}

// AddMember adds an active organization user to a project.
// The membership and audit record are created in one transaction.
func (r *ProjectRepository) AddMember(
	ctx context.Context,
	params ProjectMemberCreateParams,
) (*ent.ProjectMember, error) {
	if r.client == nil {
		return nil, fmt.Errorf("project repository has no database client")
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.ProjectID == uuid.Nil ||
		params.UserID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant, actor, project and user IDs are required")
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("starting project membership transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	// Validate the authenticated actor.
	if err := validateProjectActor(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return nil, err
	}

	// Confirm that the project belongs to this tenant.
	_, err = tx.Project.Query().
		Where(
			projectmodel.ID(params.ProjectID),
			projectmodel.TenantIDEQ(params.TenantID),
		).
		Only(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting tenant project: %w", err)
	}

	// Only active users from the same tenant can be added.
	_, err = tx.User.Query().
		Where(
			user.ID(params.UserID),
			user.TenantIDEQ(params.TenantID),
			user.IsActive(true),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrProjectMemberUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("validating project member user: %w", err)
	}

	// Prevent duplicate membership.
	exists, err := tx.ProjectMember.Query().
		Where(
			projectmembermodel.TenantIDEQ(params.TenantID),
			projectmembermodel.ProjectIDEQ(params.ProjectID),
			projectmembermodel.UserIDEQ(params.UserID),
		).
		Exist(ctx)
	if err != nil {
		return nil, fmt.Errorf("checking existing membership: %w", err)
	}
	if exists {
		return nil, ErrProjectMemberAlreadyExists
	}

	// Create membership.
	member, err := tx.ProjectMember.Create().
		SetTenantID(params.TenantID).
		SetProjectID(params.ProjectID).
		SetUserID(params.UserID).
		SetRoleInProject("MEMBER").
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, ErrProjectMemberAlreadyExists
		}
		return nil, fmt.Errorf("creating project membership: %w", err)
	}

	// Record the membership addition in the same transaction.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("project_member_added").
		SetEntityType("project_member").
		SetEntityID(member.ID.String()).
		SetMetadata(map[string]interface{}{
			"project_id": params.ProjectID.String(),
			"user_id":    params.UserID.String(),
		}).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating membership audit log: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("committing project membership: %w", err)
	}

	return member, nil
}

// RemoveMember removes a project member.
// Members with assigned tasks must be reassigned before removal.
func (r *ProjectRepository) RemoveMember(
	ctx context.Context,
	params ProjectMemberDeleteParams,
) error {
	if r.client == nil {
		return fmt.Errorf("project repository has no database client")
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.ProjectID == uuid.Nil ||
		params.UserID == uuid.Nil {
		return fmt.Errorf("valid tenant, actor, project and user IDs are required")
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("starting project member removal transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	// Validate the authenticated actor.
	if err := validateProjectActor(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return err
	}

	// Confirm that the project belongs to this tenant.
	_, err = tx.Project.Query().
		Where(
			projectmodel.ID(params.ProjectID),
			projectmodel.TenantIDEQ(params.TenantID),
		).
		Only(ctx)
	if err != nil {
		return fmt.Errorf("getting tenant project: %w", err)
	}

	// Find the exact tenant-scoped membership.
	member, err := tx.ProjectMember.Query().
		Where(
			projectmembermodel.TenantIDEQ(params.TenantID),
			projectmembermodel.ProjectIDEQ(params.ProjectID),
			projectmembermodel.UserIDEQ(params.UserID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrProjectMemberNotFound
	}
	if err != nil {
		return fmt.Errorf("getting project membership: %w", err)
	}

	// Do not remove a member while their tasks remain assigned.
	assignedTaskCount, err := tx.Task.Query().
		Where(
			taskmodel.TenantIDEQ(params.TenantID),
			taskmodel.ProjectIDEQ(params.ProjectID),
			taskmodel.AssigneeIDEQ(params.UserID),
		).
		Count(ctx)
	if err != nil {
		return fmt.Errorf("checking assigned tasks: %w", err)
	}

	if assignedTaskCount > 0 {
		return ErrProjectMemberHasAssignedTasks
	}

	// Record the removal before deleting the membership.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("project_member_removed").
		SetEntityType("project_member").
		SetEntityID(member.ID.String()).
		SetMetadata(map[string]interface{}{
			"project_id": params.ProjectID.String(),
			"user_id":    params.UserID.String(),
		}).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("creating membership removal audit log: %w", err)
	}

	if err := tx.ProjectMember.DeleteOneID(member.ID).Exec(ctx); err != nil {
		return fmt.Errorf("removing project membership: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing project member removal: %w", err)
	}

	return nil
}
