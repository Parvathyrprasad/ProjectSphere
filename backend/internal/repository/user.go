package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/predicate"
	"github.com/projectsphere/backend/ent/user"
)

var (
	ErrUserNotFound = errors.New("user not found")

	ErrUserEmailAlreadyExists = errors.New(
		"email address is already registered",
	)

	ErrUserAdminNotFound = errors.New(
		"active organization admin not found",
	)

	ErrInvalidUserRole = errors.New(
		"invalid tenant user role",
	)

	ErrCannotDeactivateSelf = errors.New(
		"an organization admin cannot deactivate their own account",
	)

	ErrCannotChangeOwnRole = errors.New(
		"an organization admin cannot change their own role",
	)

	ErrLastActiveOrgAdmin = errors.New(
		"cannot deactivate the last active organization admin",
	)
)

// UserRepository handles database operations for tenant users.
type UserRepository struct {
	client *ent.Client
}

// UserListParams contains supported user-list filters.
type UserListParams struct {
	Search    string
	Role      string
	IsActive  *bool
	SortBy    string
	SortOrder string
	Page      int
	PageSize  int
}

// UserCreateParams contains data required to create a tenant user.
// TenantID and ActorID must come from verified authentication context.
type UserCreateParams struct {
	TenantID     uuid.UUID
	ActorID      uuid.UUID
	FullName     string
	Email        string
	PasswordHash string
	Role         string
}

// UserUpdateParams contains data required to update a tenant user.
type UserUpdateParams struct {
	TenantID     uuid.UUID
	ActorID      uuid.UUID
	UserID       uuid.UUID
	FullName     string
	Email        string
	PasswordHash string
	Role         string
	IsActive     *bool
}

// UserDeleteParams contains data required to deactivate a tenant user.
type UserDeleteParams struct {
	TenantID uuid.UUID
	ActorID  uuid.UUID
	UserID   uuid.UUID
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(client *ent.Client) *UserRepository {
	return &UserRepository{
		client: client,
	}
}

// List retrieves users belonging only to the specified tenant.
func (r *UserRepository) List(
	ctx context.Context,
	tenantID uuid.UUID,
	params UserListParams,
) ([]*ent.User, int, error) {

	if r.client == nil {
		return nil, 0, fmt.Errorf(
			"user repository has no database client",
		)
	}

	if tenantID == uuid.Nil {
		return nil, 0, fmt.Errorf("valid tenant ID is required")
	}

	params, err := normalizeUserListParams(params)
	if err != nil {
		return nil, 0, err
	}

	// Every user query must be scoped to the authenticated tenant.
	conditions := []predicate.User{
		user.TenantIDEQ(tenantID),
	}

	if params.Search != "" {
		conditions = append(
			conditions,
			user.Or(
				user.FullNameContainsFold(params.Search),
				user.EmailContainsFold(params.Search),
			),
		)
	}

	if params.Role != "" {
		conditions = append(
			conditions,
			user.RoleEQ(user.Role(params.Role)),
		)
	}

	if params.IsActive != nil {
		conditions = append(
			conditions,
			user.IsActive(*params.IsActive),
		)
	}

	// Count records using the same tenant-scoped conditions.
	total, err := r.client.User.Query().
		Where(conditions...).
		Count(ctx)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"counting tenant users: %w",
			err,
		)
	}

	// Configure sorting.
	orderOption := sql.OrderDesc()

	if params.SortOrder == "asc" {
		orderOption = sql.OrderAsc()
	}

	query := r.client.User.Query().
		Where(conditions...)

	switch params.SortBy {
	case "full_name":
		query = query.Order(user.ByFullName(orderOption))

	case "created_at":
		query = query.Order(user.ByCreatedAt(orderOption))
	}

	offset := (params.Page - 1) * params.PageSize

	users, err := query.
		Limit(params.PageSize).
		Offset(offset).
		All(ctx)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"listing tenant users: %w",
			err,
		)
	}

	return users, total, nil
}

// GetByID retrieves a user only if the user belongs to the specified tenant.
func (r *UserRepository) GetByID(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (*ent.User, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"user repository has no database client",
		)
	}

	if tenantID == uuid.Nil || userID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant and user IDs are required",
		)
	}

	result, err := r.client.User.Query().
		Where(
			user.ID(userID),
			user.TenantIDEQ(tenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"getting tenant user: %w",
			err,
		)
	}

	return result, nil
}

// Create creates a tenant user and an audit record in one transaction.
func (r *UserRepository) Create(
	ctx context.Context,
	params UserCreateParams,
) (*ent.User, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"user repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant and actor IDs are required",
		)
	}

	params.FullName = strings.TrimSpace(params.FullName)
	params.Email = strings.ToLower(strings.TrimSpace(params.Email))
	params.Role = strings.ToUpper(strings.TrimSpace(params.Role))

	if err := validateUserFields(
		params.FullName,
		params.Email,
		params.PasswordHash,
		params.Role,
	); err != nil {
		return nil, err
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting user creation transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	// Verify that the actor is an active Org Admin in this tenant.
	if err := validateOrganizationAdmin(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return nil, err
	}

	// Create the tenant user.
	createdUser, err := tx.User.Create().
		SetTenantID(params.TenantID).
		SetFullName(params.FullName).
		SetEmail(params.Email).
		SetPasswordHash(params.PasswordHash).
		SetRole(user.Role(params.Role)).
		SetIsActive(true).
		Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, ErrUserEmailAlreadyExists
		}

		return nil, fmt.Errorf("creating tenant user: %w", err)
	}

	// Create the audit entry in the same transaction.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("user_created").
		SetEntityType("user").
		SetEntityID(createdUser.ID.String()).
		SetMetadata(map[string]interface{}{
			"full_name": createdUser.FullName,
			"email":     createdUser.Email,
			"role":      string(createdUser.Role),
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating user audit log: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing user creation transaction: %w",
			err,
		)
	}

	return createdUser, nil
}

// Update updates a user within the authenticated tenant.
func (r *UserRepository) Update(
	ctx context.Context,
	params UserUpdateParams,
) (*ent.User, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"user repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.UserID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, actor and user IDs are required",
		)
	}

	params.FullName = strings.TrimSpace(params.FullName)
	params.Email = strings.ToLower(strings.TrimSpace(params.Email))
	params.Role = strings.ToUpper(strings.TrimSpace(params.Role))

	if params.FullName == "" {
		return nil, fmt.Errorf("full name is required")
	}

	if len(params.FullName) > 150 {
		return nil, fmt.Errorf(
			"full name cannot exceed 150 characters",
		)
	}

	if params.Email == "" || len(params.Email) > 254 {
		return nil, fmt.Errorf("valid email address is required")
	}

	if params.Role != "" {
		if err := validateTenantUserRole(params.Role); err != nil {
			return nil, err
		}
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting user update transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := validateOrganizationAdmin(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return nil, err
	}

	// Retrieve only a user belonging to this tenant.
	existingUser, err := tx.User.Query().
		Where(
			user.ID(params.UserID),
			user.TenantIDEQ(params.TenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"getting tenant user for update: %w",
			err,
		)
	}

	// An admin cannot deactivate their own account.
	if params.ActorID == params.UserID &&
		params.IsActive != nil &&
		!*params.IsActive {
		return nil, ErrCannotDeactivateSelf
	}

	// An admin cannot remove their own organization-admin role.
	if params.ActorID == params.UserID &&
		existingUser.Role == user.Role("ORG_ADMIN") &&
		params.Role != "" &&
		params.Role != "ORG_ADMIN" {
		return nil, ErrCannotChangeOwnRole
	}

	// Prevent the tenant from losing its last active Org Admin,
	// whether that admin is being deactivated or demoted.
	willLoseAdminAccess := params.IsActive != nil && !*params.IsActive

	if params.Role != "" && params.Role != "ORG_ADMIN" {
		willLoseAdminAccess = true
	}

	if existingUser.Role == user.Role("ORG_ADMIN") &&
		existingUser.IsActive &&
		willLoseAdminAccess {

		if err := ensureAnotherActiveOrgAdmin(
			ctx,
			tx,
			params.TenantID,
			params.UserID,
		); err != nil {
			return nil, err
		}
	}

	updateQuery := tx.User.UpdateOneID(params.UserID).
		SetFullName(params.FullName).
		SetEmail(params.Email)

	if params.Role != "" {
		updateQuery.SetRole(user.Role(params.Role))
	}

	if params.PasswordHash != "" {
		updateQuery.SetPasswordHash(params.PasswordHash)
	}

	if params.IsActive != nil {
		updateQuery.SetIsActive(*params.IsActive)
	}

	updatedUser, err := updateQuery.Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, ErrUserEmailAlreadyExists
		}

		return nil, fmt.Errorf("updating tenant user: %w", err)
	}

	// Record the update in the audit log.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("user_updated").
		SetEntityType("user").
		SetEntityID(updatedUser.ID.String()).
		SetMetadata(map[string]interface{}{
			"full_name": updatedUser.FullName,
			"email":     updatedUser.Email,
			"role":      string(updatedUser.Role),
			"is_active": updatedUser.IsActive,
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating user update audit log: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing user update transaction: %w",
			err,
		)
	}

	return updatedUser, nil
}

// Deactivate performs a safe soft deletion of a tenant user.
// The user record is retained to preserve historical relationships and audit logs.
func (r *UserRepository) Deactivate(
	ctx context.Context,
	params UserDeleteParams,
) error {

	if r.client == nil {
		return fmt.Errorf(
			"user repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.UserID == uuid.Nil {
		return fmt.Errorf(
			"valid tenant, actor and user IDs are required",
		)
	}

	if params.ActorID == params.UserID {
		return ErrCannotDeactivateSelf
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf(
			"starting user deactivation transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := validateOrganizationAdmin(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return err
	}

	// Retrieve the target user within the authenticated tenant.
	targetUser, err := tx.User.Query().
		Where(
			user.ID(params.UserID),
			user.TenantIDEQ(params.TenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrUserNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"getting tenant user for deactivation: %w",
			err,
		)
	}

	if !targetUser.IsActive {
		return ErrUserNotFound
	}

	// Do not deactivate the last active Org Admin.
	if targetUser.Role == user.Role("ORG_ADMIN") {
		if err := ensureAnotherActiveOrgAdmin(
			ctx,
			tx,
			params.TenantID,
			params.UserID,
		); err != nil {
			return err
		}
	}

	// Soft-delete the user by setting is_active to false.
	_, err = tx.User.UpdateOneID(params.UserID).
		SetIsActive(false).
		Save(ctx)

	if err != nil {
		return fmt.Errorf("deactivating tenant user: %w", err)
	}

	// Preserve the audit history.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("user_deactivated").
		SetEntityType("user").
		SetEntityID(targetUser.ID.String()).
		SetMetadata(map[string]interface{}{
			"full_name": targetUser.FullName,
			"email":     targetUser.Email,
			"role":      string(targetUser.Role),
		}).
		Save(ctx)

	if err != nil {
		return fmt.Errorf(
			"creating user deactivation audit log: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"committing user deactivation transaction: %w",
			err,
		)
	}

	return nil
}

// validateOrganizationAdmin verifies that the actor is an active Org Admin
// belonging to the specified tenant.
func validateOrganizationAdmin(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	actorID uuid.UUID,
) error {

	_, err := tx.User.Query().
		Where(
			user.ID(actorID),
			user.TenantIDEQ(tenantID),
			user.RoleEQ(user.Role("ORG_ADMIN")),
			user.IsActive(true),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrUserAdminNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"validating organization admin: %w",
			err,
		)
	}

	return nil
}

// validateTenantUserRole prevents an Org Admin from creating a Super Admin.
func validateTenantUserRole(role string) error {
	switch role {
	case "ORG_ADMIN", "PROJECT_MANAGER", "TEAM_MEMBER":
		return nil

	default:
		return ErrInvalidUserRole
	}
}

// validateUserFields validates new user details.
func validateUserFields(
	fullName string,
	email string,
	passwordHash string,
	role string,
) error {

	if fullName == "" {
		return fmt.Errorf("full name is required")
	}

	if len(fullName) > 150 {
		return fmt.Errorf("full name cannot exceed 150 characters")
	}

	if email == "" || len(email) > 254 {
		return fmt.Errorf("valid email address is required")
	}

	if passwordHash == "" {
		return fmt.Errorf("password hash is required")
	}

	return validateTenantUserRole(role)
}

// ensureAnotherActiveOrgAdmin prevents deactivation or demotion
// of the final active Org Admin in a tenant.
func ensureAnotherActiveOrgAdmin(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	excludedUserID uuid.UUID,
) error {

	count, err := tx.User.Query().
		Where(
			user.TenantIDEQ(tenantID),
			user.RoleEQ(user.Role("ORG_ADMIN")),
			user.IsActive(true),
			user.IDNEQ(excludedUserID),
		).
		Count(ctx)

	if err != nil {
		return fmt.Errorf(
			"checking active organization admins: %w",
			err,
		)
	}

	if count == 0 {
		return ErrLastActiveOrgAdmin
	}

	return nil
}

// normalizeUserListParams validates filters and applies safe defaults.
func normalizeUserListParams(
	params UserListParams,
) (UserListParams, error) {

	params.Search = strings.TrimSpace(params.Search)

	if len(params.Search) > 200 {
		return params, fmt.Errorf(
			"search query cannot exceed 200 characters",
		)
	}

	params.Role = strings.ToUpper(strings.TrimSpace(params.Role))

	if params.Role != "" {
		if err := validateTenantUserRole(params.Role); err != nil {
			return params, err
		}
	}

	params.SortBy = strings.ToLower(strings.TrimSpace(params.SortBy))

	if params.SortBy == "" {
		params.SortBy = "created_at"
	}

	switch params.SortBy {
	case "full_name", "created_at":
	default:
		return params, fmt.Errorf("unsupported user sort field")
	}

	params.SortOrder = strings.ToLower(strings.TrimSpace(params.SortOrder))

	if params.SortOrder == "" {
		params.SortOrder = "desc"
	}

	if params.SortOrder != "asc" && params.SortOrder != "desc" {
		return params, fmt.Errorf("sort_order must be asc or desc")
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
