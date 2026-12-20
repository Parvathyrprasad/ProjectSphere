package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/predicate"
	"github.com/projectsphere/backend/ent/project"
	"github.com/projectsphere/backend/ent/user"
)

var (
	ErrProjectManagerNotFound = errors.New(
		"active project manager not found in tenant",
	)

	ErrProjectHasRelatedRecords = errors.New(
		"project has tasks or members and cannot be deleted",
	)
)

// ProjectRepository handles database operations for projects.
type ProjectRepository struct {
	client *ent.Client
}

// ProjectListParams contains supported project-list filters.
type ProjectListParams struct {
	Search    string
	Status    string
	Priority  string
	SortBy    string
	SortOrder string
	Page      int
	PageSize  int
}

// ProjectCreateParams contains data required to create a project.
// TenantID and ActorID must come from verified authentication context.
type ProjectCreateParams struct {
	TenantID    uuid.UUID
	ActorID     uuid.UUID
	ManagerID   uuid.UUID
	Name        string
	Description string
	Status      string
	Priority    string
	StartDate   *time.Time
	EndDate     *time.Time
}

// ProjectUpdateParams contains data required to update a project.
type ProjectUpdateParams struct {
	TenantID    uuid.UUID
	ActorID     uuid.UUID
	ProjectID   uuid.UUID
	ManagerID   uuid.UUID
	Name        string
	Description string
	Status      string
	Priority    string
	StartDate   *time.Time
	EndDate     *time.Time
}

// ProjectDeleteParams contains data required to delete a project.
type ProjectDeleteParams struct {
	TenantID  uuid.UUID
	ActorID   uuid.UUID
	ProjectID uuid.UUID
}

// NewProjectRepository creates a new ProjectRepository.
func NewProjectRepository(client *ent.Client) *ProjectRepository {
	return &ProjectRepository{
		client: client,
	}
}

// List retrieves projects belonging to a specific tenant.
// Manager details are eager-loaded for the API response.
func (r *ProjectRepository) List(
	ctx context.Context,
	tenantID uuid.UUID,
	params ProjectListParams,
) ([]*ent.Project, int, error) {

	if r.client == nil {
		return nil, 0, fmt.Errorf(
			"project repository has no database client",
		)
	}

	if tenantID == uuid.Nil {
		return nil, 0, fmt.Errorf("valid tenant ID is required")
	}

	params, err := normalizeProjectListParams(params)
	if err != nil {
		return nil, 0, err
	}

	// Tenant filtering is mandatory.
	conditions := []predicate.Project{
		project.TenantIDEQ(tenantID),
	}

	if params.Search != "" {
		conditions = append(
			conditions,
			project.NameContainsFold(params.Search),
		)
	}

	if params.Status != "" {
		conditions = append(
			conditions,
			project.StatusEQ(project.Status(params.Status)),
		)
	}

	if params.Priority != "" {
		conditions = append(
			conditions,
			project.PriorityEQ(project.Priority(params.Priority)),
		)
	}

	// Count using exactly the same tenant-scoped conditions.
	total, err := r.client.Project.Query().
		Where(conditions...).
		Count(ctx)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"counting tenant projects: %w",
			err,
		)
	}

	offset := (params.Page - 1) * params.PageSize

	orderOption := sql.OrderDesc()

	if params.SortOrder == "asc" {
		orderOption = sql.OrderAsc()
	}

	// Eager-load the manager relationship.
	query := r.client.Project.Query().
		Where(conditions...).
		WithManager()

	switch params.SortBy {
	case "name":
		query = query.Order(project.ByName(orderOption))

	case "created_at":
		query = query.Order(project.ByCreatedAt(orderOption))
	}

	projects, err := query.
		Limit(params.PageSize).
		Offset(offset).
		All(ctx)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"listing tenant projects: %w",
			err,
		)
	}

	return projects, total, nil
}

// GetByID retrieves a project only if it belongs to the specified tenant.
// Manager details are eager-loaded for the API response.
func (r *ProjectRepository) GetByID(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
) (*ent.Project, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"project repository has no database client",
		)
	}

	if tenantID == uuid.Nil || projectID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant and project IDs are required",
		)
	}

	result, err := r.client.Project.Query().
		Where(
			project.ID(projectID),
			project.TenantIDEQ(tenantID),
		).
		WithManager().
		Only(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"getting tenant project: %w",
			err,
		)
	}

	return result, nil
}

// Create creates a project and its audit record in one transaction.
func (r *ProjectRepository) Create(
	ctx context.Context,
	params ProjectCreateParams,
) (*ent.Project, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"project repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.ManagerID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, actor and manager IDs are required",
		)
	}

	params.Name = strings.TrimSpace(params.Name)
	params.Description = strings.TrimSpace(params.Description)
	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))
	params.Priority = strings.ToUpper(strings.TrimSpace(params.Priority))

	if params.Status == "" {
		params.Status = "PLANNED"
	}

	if params.Priority == "" {
		params.Priority = "MEDIUM"
	}

	if err := validateProjectFields(
		params.Name,
		params.Description,
		params.Status,
		params.Priority,
		params.StartDate,
		params.EndDate,
	); err != nil {
		return nil, err
	}

	// Start transaction.
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting project transaction: %w",
			err,
		)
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

	// Validate the project manager.
	if err := validateProjectManager(
		ctx,
		tx,
		params.TenantID,
		params.ManagerID,
	); err != nil {
		return nil, err
	}

	// Create the project.
	createQuery := tx.Project.Create().
		SetTenantID(params.TenantID).
		SetManagerID(params.ManagerID).
		SetName(params.Name).
		SetDescription(params.Description).
		SetStatus(project.Status(params.Status)).
		SetPriority(project.Priority(params.Priority))

	if params.StartDate != nil {
		createQuery.SetStartDate(*params.StartDate)
	}

	if params.EndDate != nil {
		createQuery.SetEndDate(*params.EndDate)
	}

	createdProject, err := createQuery.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating project: %w", err)
	}

	// Create audit record within the same transaction.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("project_created").
		SetEntityType("project").
		SetEntityID(createdProject.ID.String()).
		SetMetadata(map[string]interface{}{
			"project_name": createdProject.Name,
			"manager_id":   params.ManagerID.String(),
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating project audit log: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing project transaction: %w",
			err,
		)
	}

	return createdProject, nil
}

// Update updates a tenant-owned project and writes its audit record
// in the same transaction.
func (r *ProjectRepository) Update(
	ctx context.Context,
	params ProjectUpdateParams,
) (*ent.Project, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"project repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.ProjectID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, actor and project IDs are required",
		)
	}

	params.Name = strings.TrimSpace(params.Name)
	params.Description = strings.TrimSpace(params.Description)
	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))
	params.Priority = strings.ToUpper(strings.TrimSpace(params.Priority))

	if err := validateProjectFields(
		params.Name,
		params.Description,
		params.Status,
		params.Priority,
		params.StartDate,
		params.EndDate,
	); err != nil {
		return nil, err
	}

	// Start transaction.
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting project update transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	// 1. Verify the authenticated actor belongs to the tenant.
	if err := validateProjectActor(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return nil, err
	}

	// 2. Retrieve the project using both project ID and tenant ID.
	existingProject, err := tx.Project.Query().
		Where(
			project.ID(params.ProjectID),
			project.TenantIDEQ(params.TenantID),
		).
		Only(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"getting project for update: %w",
			err,
		)
	}

	// 3. Retain the existing manager if no new manager is provided.
	managerID := params.ManagerID

	if managerID == uuid.Nil {
		managerID = existingProject.ManagerID
	}

	// 4. Validate the selected manager.
	if err := validateProjectManager(
		ctx,
		tx,
		params.TenantID,
		managerID,
	); err != nil {
		return nil, err
	}

	// 5. Retain existing status and priority if omitted.
	status := params.Status

	if status == "" {
		status = string(existingProject.Status)
	}

	priority := params.Priority

	if priority == "" {
		priority = string(existingProject.Priority)
	}

	// 6. Build the update query.
	//
	// IMPORTANT:
	// Do not call ClearStartDate or ClearEndDate here.
	// Each date column must be assigned exactly once.
	updateQuery := tx.Project.UpdateOneID(params.ProjectID).
		SetManagerID(managerID).
		SetName(params.Name).
		SetDescription(params.Description).
		SetStatus(project.Status(status)).
		SetPriority(project.Priority(priority))

	// 7. Update or clear start_date exactly once.
	if params.StartDate != nil {
		updateQuery.SetStartDate(*params.StartDate)
	} else {
		updateQuery.ClearStartDate()
	}

	// 8. Update or clear end_date exactly once.
	if params.EndDate != nil {
		updateQuery.SetEndDate(*params.EndDate)
	} else {
		updateQuery.ClearEndDate()
	}

	// 9. Save the updated project.
	updatedProject, err := updateQuery.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"updating project: %w",
			err,
		)
	}

	// 10. Record the update in the same transaction.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("project_updated").
		SetEntityType("project").
		SetEntityID(updatedProject.ID.String()).
		SetMetadata(map[string]interface{}{
			"project_name": updatedProject.Name,
			"manager_id":   managerID.String(),
			"status":       string(updatedProject.Status),
			"priority":     string(updatedProject.Priority),
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating project update audit log: %w",
			err,
		)
	}

	// 11. Commit the project update and audit record together.
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing project update transaction: %w",
			err,
		)
	}

	return updatedProject, nil
}

// Delete deletes a project only when it has no tasks or members.
// The deletion and audit record are performed in one transaction.
func (r *ProjectRepository) Delete(
	ctx context.Context,
	params ProjectDeleteParams,
) error {

	if r.client == nil {
		return fmt.Errorf(
			"project repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.ProjectID == uuid.Nil {
		return fmt.Errorf(
			"valid tenant, actor and project IDs are required",
		)
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf(
			"starting project deletion transaction: %w",
			err,
		)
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

	// Verify that the project belongs to this tenant.
	existingProject, err := tx.Project.Query().
		Where(
			project.ID(params.ProjectID),
			project.TenantIDEQ(params.TenantID),
		).
		Only(ctx)

	if err != nil {
		return fmt.Errorf(
			"getting project for deletion: %w",
			err,
		)
	}

	// Check whether the project has tasks.
	taskCount, err := existingProject.QueryTasks().Count(ctx)
	if err != nil {
		return fmt.Errorf(
			"checking project tasks: %w",
			err,
		)
	}

	// Check whether the project has members.
	memberCount, err := existingProject.QueryMembers().Count(ctx)
	if err != nil {
		return fmt.Errorf(
			"checking project members: %w",
			err,
		)
	}

	// Prevent deletion when related records exist.
	if taskCount > 0 || memberCount > 0 {
		return ErrProjectHasRelatedRecords
	}

	// Write the deletion audit event before deleting the project.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("project_deleted").
		SetEntityType("project").
		SetEntityID(existingProject.ID.String()).
		SetMetadata(map[string]interface{}{
			"project_name": existingProject.Name,
			"task_count":   taskCount,
			"member_count": memberCount,
		}).
		Save(ctx)

	if err != nil {
		return fmt.Errorf(
			"creating project deletion audit log: %w",
			err,
		)
	}

	// Delete the project.
	if err := tx.Project.DeleteOneID(params.ProjectID).Exec(ctx); err != nil {
		return fmt.Errorf("deleting project: %w", err)
	}

	// Commit the deletion and audit event together.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"committing project deletion transaction: %w",
			err,
		)
	}

	return nil
}

// validateProjectActor verifies that the actor is active
// and belongs to the authenticated tenant.
func validateProjectActor(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	actorID uuid.UUID,
) error {

	_, err := tx.User.Query().
		Where(
			user.ID(actorID),
			user.TenantIDEQ(tenantID),
			user.IsActive(true),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return fmt.Errorf(
			"authenticated user does not belong to tenant",
		)
	}

	if err != nil {
		return fmt.Errorf(
			"validating authenticated user: %w",
			err,
		)
	}

	return nil
}

// validateProjectManager verifies that a manager is active,
// has the PROJECT_MANAGER role, and belongs to the same tenant.
func validateProjectManager(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	managerID uuid.UUID,
) error {

	if managerID == uuid.Nil {
		return ErrProjectManagerNotFound
	}

	_, err := tx.User.Query().
		Where(
			user.ID(managerID),
			user.TenantIDEQ(tenantID),
			user.IsActive(true),
			user.RoleEQ(user.Role("PROJECT_MANAGER")),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrProjectManagerNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"validating project manager: %w",
			err,
		)
	}

	return nil
}

// validateProjectFields validates common project fields.
func validateProjectFields(
	name string,
	description string,
	status string,
	priority string,
	startDate *time.Time,
	endDate *time.Time,
) error {

	if name == "" {
		return fmt.Errorf("project name is required")
	}

	if len(name) > 200 {
		return fmt.Errorf(
			"project name cannot exceed 200 characters",
		)
	}

	if len(description) > 5000 {
		return fmt.Errorf(
			"description cannot exceed 5000 characters",
		)
	}

	if status != "" {
		switch status {
		case "PLANNED", "ACTIVE", "COMPLETED", "ON_HOLD":
		default:
			return fmt.Errorf("invalid project status")
		}
	}

	if priority != "" {
		switch priority {
		case "LOW", "MEDIUM", "HIGH":
		default:
			return fmt.Errorf("invalid project priority")
		}
	}

	if startDate != nil &&
		endDate != nil &&
		endDate.Before(*startDate) {
		return fmt.Errorf(
			"end date cannot be before start date",
		)
	}

	return nil
}

// normalizeProjectListParams validates filters and applies safe defaults.
func normalizeProjectListParams(
	params ProjectListParams,
) (ProjectListParams, error) {

	params.Search = strings.TrimSpace(params.Search)

	if len(params.Search) > 200 {
		return params, fmt.Errorf(
			"search query cannot exceed 200 characters",
		)
	}

	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))

	if params.Status != "" {
		switch params.Status {
		case "PLANNED", "ACTIVE", "COMPLETED", "ON_HOLD":
		default:
			return params, fmt.Errorf("invalid project status")
		}
	}

	params.Priority = strings.ToUpper(strings.TrimSpace(params.Priority))

	if params.Priority != "" {
		switch params.Priority {
		case "LOW", "MEDIUM", "HIGH":
		default:
			return params, fmt.Errorf("invalid project priority")
		}
	}

	params.SortBy = strings.ToLower(strings.TrimSpace(params.SortBy))

	if params.SortBy == "" {
		params.SortBy = "created_at"
	}

	switch params.SortBy {
	case "name", "created_at":
	default:
		return params, fmt.Errorf("unsupported project sort field")
	}

	params.SortOrder = strings.ToLower(strings.TrimSpace(params.SortOrder))

	if params.SortOrder == "" {
		params.SortOrder = "desc"
	}

	if params.SortOrder != "asc" && params.SortOrder != "desc" {
		return params, fmt.Errorf(
			"sort_order must be asc or desc",
		)
	}

	if params.Page < 1 {
		params.Page = 1
	}

	if params.Page > 1000000 {
		return params, fmt.Errorf("page number is too large")
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	return params, nil
}
