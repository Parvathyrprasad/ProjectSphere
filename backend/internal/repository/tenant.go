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
)

var (
	ErrTenantNotFound      = errors.New("tenant not found")
	ErrInvalidTenantStatus = errors.New(
		"tenant status must be ACTIVE or INACTIVE",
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

// NewTenantRepository creates a new TenantRepository.
func NewTenantRepository(client *ent.Client) *TenantRepository {
	return &TenantRepository{
		client: client,
	}
}

// List retrieves tenants with optional filters and pagination.
func (r *TenantRepository) List(
	ctx context.Context,
	params TenantListParams,
) ([]*ent.Tenant, int, error) {

	if r.client == nil {
		return nil, 0, fmt.Errorf(
			"tenant repository has no database client",
		)
	}

	// Apply default pagination.
	if params.Page < 1 {
		params.Page = 1
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	// Build the count query.
	countQuery := r.client.Tenant.Query()

	// Build the list query.
	listQuery := r.client.Tenant.Query()

	if params.Search != "" {
		search := strings.TrimSpace(params.Search)

		countQuery = countQuery.Where(
			tenant.NameContainsFold(search),
		)

		listQuery = listQuery.Where(
			tenant.NameContainsFold(search),
		)
	}

	if params.Status != "" {
		status := tenant.Status(params.Status)

		countQuery = countQuery.Where(
			tenant.StatusEQ(status),
		)

		listQuery = listQuery.Where(
			tenant.StatusEQ(status),
		)
	}

	// Count matching tenants.
	total, err := countQuery.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf(
			"counting tenants: %w",
			err,
		)
	}

	offset := (params.Page - 1) * params.PageSize

	// Retrieve tenants, newest first.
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
		return nil, fmt.Errorf(
			"tenant repository has no database client",
		)
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid actor ID is required")
	}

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

	if params.ActorID == uuid.Nil || params.TenantID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid actor and tenant IDs are required",
		)
	}

	params.Status = strings.ToUpper(
		strings.TrimSpace(params.Status),
	)

	if params.Status != "ACTIVE" &&
		params.Status != "INACTIVE" {
		return nil, ErrInvalidTenantStatus
	}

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

	updatedTenant, err := tx.Tenant.UpdateOneID(params.TenantID).
		SetStatus(newStatus).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"updating tenant status: %w",
			err,
		)
	}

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

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing tenant status transaction: %w",
			err,
		)
	}

	return updatedTenant, nil
}
