package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/tenant"
	"github.com/projectsphere/backend/ent/user"
)

var (
	ErrTenantNotFound = errors.New("tenant not found")

	ErrInvalidTenantStatus = errors.New(
		"tenant status must be ACTIVE or INACTIVE",
	)

	ErrTenantAdminEmailExists = errors.New(
		"an account with this admin email already exists",
	)
)

// TenantRepository handles platform-level tenant database operations.
type TenantRepository struct {
	client *ent.Client
}

// TenantListParams contains tenant listing filters and pagination.
type TenantListParams struct {
	Search   string
	Status   string
	Page     int
	PageSize int
}

// TenantCreateParams contains the data required to create
// an organization and its first Organization Admin.
type TenantCreateParams struct {
	ActorID           uuid.UUID
	Name              string
	Slug              string
	ContactEmail      string
	AdminFullName     string
	AdminEmail        string
	AdminPasswordHash string
}

// TenantStatusUpdateParams contains the data required to update tenant status.
type TenantStatusUpdateParams struct {
	ActorID  uuid.UUID
	TenantID uuid.UUID
	Status   string
}

// NewTenantRepository creates a new TenantRepository.
func NewTenantRepository(client *ent.Client) *TenantRepository {
	return &TenantRepository{
		client: client,
	}
}

// List retrieves tenants with optional search, status filtering and pagination.
func (r *TenantRepository) List(
	ctx context.Context,
	params TenantListParams,
) ([]*ent.Tenant, int, error) {

	if r.client == nil {
		return nil, 0, fmt.Errorf(
			"tenant repository has no database client",
		)
	}

	// Normalize pagination.
	if params.Page < 1 {
		params.Page = 1
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	// Normalize search and status.
	search := strings.TrimSpace(params.Search)

	statusValue := strings.ToUpper(
		strings.TrimSpace(params.Status),
	)

	// Build independent count and list queries.
	countQuery := r.client.Tenant.Query()
	listQuery := r.client.Tenant.Query()

	// Search across organization name, contact email and slug.
	if search != "" {
		searchPredicate := tenant.Or(
			tenant.NameContainsFold(search),
			tenant.ContactEmailContainsFold(search),
			tenant.SlugContainsFold(search),
		)

		countQuery = countQuery.Where(searchPredicate)
		listQuery = listQuery.Where(searchPredicate)
	}

	// Apply the selected status filter.
	if statusValue != "" {
		if statusValue != "ACTIVE" &&
			statusValue != "INACTIVE" {
			return nil, 0, ErrInvalidTenantStatus
		}

		status := tenant.Status(statusValue)

		countQuery = countQuery.Where(
			tenant.StatusEQ(status),
		)

		listQuery = listQuery.Where(
			tenant.StatusEQ(status),
		)
	}

	// Count all records matching the search and status filters.
	total, err := countQuery.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf(
			"counting tenants: %w",
			err,
		)
	}

	// Calculate pagination offset.
	offset := (params.Page - 1) * params.PageSize

	// Retrieve the matching tenant records.
	// Newest organizations appear first.
	tenants, err := listQuery.
		Order(tenant.ByCreatedAt(sql.OrderDesc())).
		Limit(params.PageSize).
		Offset(offset).
		All(ctx)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"listing tenants: %w",
			err,
		)
	}

	return tenants, total, nil
}

// Create creates an organization, its first Organization Admin,
// and its platform audit record in one transaction.
func (r *TenantRepository) Create(
	ctx context.Context,
	params TenantCreateParams,
) (*ent.Tenant, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"tenant repository has no database client",
		)
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid actor ID is required",
		)
	}

	// Normalize input defensively.
	params.Name = strings.TrimSpace(params.Name)
	params.Slug = strings.ToLower(
		strings.TrimSpace(params.Slug),
	)
	params.ContactEmail = strings.ToLower(
		strings.TrimSpace(params.ContactEmail),
	)
	params.AdminFullName = strings.TrimSpace(
		params.AdminFullName,
	)
	params.AdminEmail = strings.ToLower(
		strings.TrimSpace(params.AdminEmail),
	)
	params.AdminPasswordHash = strings.TrimSpace(
		params.AdminPasswordHash,
	)

	if params.Name == "" ||
		params.Slug == "" ||
		params.ContactEmail == "" ||
		params.AdminFullName == "" ||
		params.AdminEmail == "" ||
		params.AdminPasswordHash == "" {

		return nil, fmt.Errorf(
			"organization and first admin details are required",
		)
	}

	// Begin transaction.
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting tenant creation transaction: %w",
			err,
		)
	}

	// Roll back automatically if any operation fails.
	defer func() {
		_ = tx.Rollback()
	}()

	// Check whether the admin email is already registered.
	// User email addresses are globally unique in this application.
	emailExists, err := tx.User.Query().
		Where(user.Email(params.AdminEmail)).
		Exist(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"checking organization admin email: %w",
			err,
		)
	}

	if emailExists {
		return nil, ErrTenantAdminEmailExists
	}

	// 1. Create the organization.
	createdTenant, err := tx.Tenant.Create().
		SetName(params.Name).
		SetSlug(params.Slug).
		SetContactEmail(params.ContactEmail).
		SetStatus(tenant.StatusACTIVE).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating tenant: %w",
			err,
		)
	}

	// 2. Create the first Organization Admin.
	// The admin is linked directly to the newly created tenant.
	_, err = tx.User.Create().
		SetTenantID(createdTenant.ID).
		SetFullName(params.AdminFullName).
		SetEmail(params.AdminEmail).
		SetPasswordHash(params.AdminPasswordHash).
		SetRole(user.RoleORG_ADMIN).
		SetIsActive(true).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating first organization admin: %w",
			err,
		)
	}

	// 3. Record the platform-level audit event.
	// TenantID is intentionally omitted, preserving existing behavior.
	_, err = tx.AuditLog.Create().
		SetActorID(params.ActorID).
		SetAction("tenant_created").
		SetEntityType("tenant").
		SetEntityID(createdTenant.ID.String()).
		SetMetadata(map[string]interface{}{
			"tenant_name":   createdTenant.Name,
			"slug":          createdTenant.Slug,
			"status":        string(createdTenant.Status),
			"admin_email":   params.AdminEmail,
			"admin_created": true,
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating tenant audit log: %w",
			err,
		)
	}

	// 4. Commit the organization, admin and audit record together.
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing tenant creation transaction: %w",
			err,
		)
	}

	return createdTenant, nil
}

// UpdateStatus changes a tenant's status and records an audit event.
func (r *TenantRepository) UpdateStatus(
	ctx context.Context,
	params TenantStatusUpdateParams,
) (*ent.Tenant, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"tenant repository has no database client",
		)
	}

	if params.ActorID == uuid.Nil ||
		params.TenantID == uuid.Nil {

		return nil, fmt.Errorf(
			"valid actor and tenant IDs are required",
		)
	}

	// Normalize and validate status.
	params.Status = strings.ToUpper(
		strings.TrimSpace(params.Status),
	)

	if params.Status != "ACTIVE" &&
		params.Status != "INACTIVE" {

		return nil, ErrInvalidTenantStatus
	}

	// Begin transaction.
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting tenant status transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	// Retrieve the existing tenant.
	existingTenant, err := tx.Tenant.Query().
		Where(tenant.ID(params.TenantID)).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTenantNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"getting tenant before status update: %w",
			err,
		)
	}

	oldStatus := string(existingTenant.Status)

	// Avoid creating unnecessary audit events.
	if oldStatus == params.Status {
		return existingTenant, nil
	}

	newStatus := tenant.Status(params.Status)

	// Update tenant status.
	updatedTenant, err := tx.Tenant.UpdateOneID(params.TenantID).
		SetStatus(newStatus).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"updating tenant status: %w",
			err,
		)
	}

	// Determine audit action.
	action := "tenant_activated"

	if newStatus == tenant.StatusINACTIVE {
		action = "tenant_deactivated"
	}

	// Record the platform-level audit event.
	_, err = tx.AuditLog.Create().
		SetActorID(params.ActorID).
		SetAction(action).
		SetEntityType("tenant").
		SetEntityID(updatedTenant.ID.String()).
		SetMetadata(map[string]interface{}{
			"previous_status": oldStatus,
			"new_status":      string(newStatus),
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating tenant status audit log: %w",
			err,
		)
	}

	// Commit status update and audit event together.
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing tenant status transaction: %w",
			err,
		)
	}

	return updatedTenant, nil
}
