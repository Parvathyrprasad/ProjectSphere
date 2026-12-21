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

	ErrInvalidTenantProfile = errors.New(
		"tenant name and valid contact email are required",
	)

	ErrTenantActorNotAuthorized = errors.New(
		"actor is not an active organization admin of this tenant",
	)
)

// TenantRepository handles tenant database operations.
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

// TenantCreateParams contains the data required to create a tenant.
type TenantCreateParams struct {
	ActorID      uuid.UUID
	Name         string
	Slug         string
	ContactEmail string
}

// TenantStatusUpdateParams contains the data required to update tenant status.
type TenantStatusUpdateParams struct {
	ActorID  uuid.UUID
	TenantID uuid.UUID
	Status   string
}

// TenantProfileUpdateParams contains the data required
// to update an organization's editable profile fields.
type TenantProfileUpdateParams struct {
	ActorID      uuid.UUID
	TenantID     uuid.UUID
	Name         string
	ContactEmail string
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

	// Count records matching the filters.
	total, err := countQuery.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf(
			"counting tenants: %w",
			err,
		)
	}

	// Calculate pagination offset.
	offset := (params.Page - 1) * params.PageSize

	// Retrieve matching tenants, newest first.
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

// Create creates a tenant and its audit record in one transaction.
func (r *TenantRepository) Create(
	ctx context.Context,
	params TenantCreateParams,
) (*ent.Tenant, error) {
	if r.client == nil {
		return nil, fmt.Errorf("tenant repository has no database client")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid actor ID is required",
		)
	}

	// Normalize input.
	params.Name = strings.TrimSpace(params.Name)
	params.Slug = strings.TrimSpace(params.Slug)
	params.ContactEmail = strings.TrimSpace(params.ContactEmail)

	if params.Name == "" ||
		params.Slug == "" ||
		params.ContactEmail == "" {
		return nil, fmt.Errorf(
			"name, slug and contact email are required",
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

	defer func() {
		_ = tx.Rollback()
	}()

	// Create the tenant.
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

	// Record the platform-level audit event.
	// TenantID is intentionally omitted.
	_, err = tx.AuditLog.Create().
		SetActorID(params.ActorID).
		SetAction("tenant_created").
		SetEntityType("tenant").
		SetEntityID(createdTenant.ID.String()).
		SetMetadata(map[string]interface{}{
			"tenant_name": createdTenant.Name,
			"slug":        createdTenant.Slug,
			"status":      string(createdTenant.Status),
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating tenant audit log: %w",
			err,
		)
	}

	// Commit tenant creation and audit record together.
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

	// Avoid unnecessary audit events.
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

// GetProfile retrieves an organization's profile using its authenticated tenant ID.
func (r *TenantRepository) GetProfile(
	ctx context.Context,
	tenantID uuid.UUID,
) (*ent.Tenant, error) {
	if r.client == nil {
		return nil, fmt.Errorf(
			"tenant repository has no database client",
		)
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	result, err := r.client.Tenant.Query().
		Where(tenant.ID(tenantID)).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTenantNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"retrieving organization profile: %w",
			err,
		)
	}

	return result, nil
}

// UpdateProfile updates an organization's editable profile fields
// and records the change in the same database transaction.
func (r *TenantRepository) UpdateProfile(
	ctx context.Context,
	params TenantProfileUpdateParams,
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

	// Normalize input.
	params.Name = strings.TrimSpace(params.Name)
	params.ContactEmail = strings.ToLower(
		strings.TrimSpace(params.ContactEmail),
	)

	if params.Name == "" ||
		params.ContactEmail == "" {
		return nil, ErrInvalidTenantProfile
	}

	// Begin transaction.
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting organization profile transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	// Retrieve only the tenant selected by the authenticated context.
	existingTenant, err := tx.Tenant.Query().
		Where(tenant.ID(params.TenantID)).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTenantNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"retrieving organization before profile update: %w",
			err,
		)
	}

	// Verify that the actor is an active Organization Admin
	// belonging to the same tenant.
	_, err = tx.User.Query().
		Where(
			user.ID(params.ActorID),
			user.TenantIDEQ(params.TenantID),
			user.RoleEQ(user.RoleORG_ADMIN),
			user.IsActiveEQ(true),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTenantActorNotAuthorized
	}

	if err != nil {
		return nil, fmt.Errorf(
			"validating organization admin: %w",
			err,
		)
	}

	// Avoid unnecessary updates and audit records.
	if existingTenant.Name == params.Name &&
		existingTenant.ContactEmail == params.ContactEmail {
		return existingTenant, nil
	}

	// Update only the editable fields.
	// Slug and status remain unchanged.
	updatedTenant, err := tx.Tenant.UpdateOneID(params.TenantID).
		SetName(params.Name).
		SetContactEmail(params.ContactEmail).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"updating organization profile: %w",
			err,
		)
	}

	// Record a tenant-scoped audit event.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("tenant_profile_updated").
		SetEntityType("tenant").
		SetEntityID(updatedTenant.ID.String()).
		SetMetadata(map[string]interface{}{
			"previous_name":          existingTenant.Name,
			"new_name":               updatedTenant.Name,
			"previous_contact_email": existingTenant.ContactEmail,
			"new_contact_email":      updatedTenant.ContactEmail,
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating organization profile audit log: %w",
			err,
		)
	}

	// Commit profile update and audit event together.
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing organization profile update: %w",
			err,
		)
	}

	return updatedTenant, nil
}
