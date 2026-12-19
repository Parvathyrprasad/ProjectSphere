package repository

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/auditlog"
	"github.com/projectsphere/backend/ent/predicate"
)

// AuditRepository handles audit log database operations.
type AuditRepository struct {
	client *ent.Client
}

// AuditListParams contains filters and pagination options.
type AuditListParams struct {
	ActorID    *uuid.UUID
	Action     string
	EntityType string
	EntityID   string
	From       *time.Time
	To         *time.Time
	Page       int
	PageSize   int
}

// NewAuditRepository creates an AuditRepository.
func NewAuditRepository(client *ent.Client) *AuditRepository {
	return &AuditRepository{client: client}
}

// ListTenant retrieves audit logs belonging to one tenant.
func (r *AuditRepository) ListTenant(
	ctx context.Context,
	tenantID uuid.UUID,
	params AuditListParams,
) ([]*ent.AuditLog, int, error) {
	if tenantID == uuid.Nil {
		return nil, 0, fmt.Errorf("valid tenant ID is required")
	}

	return r.list(ctx, []predicate.AuditLog{
		auditlog.TenantIDEQ(tenantID),
	}, params)
}

// ListAll retrieves audit logs across all tenants.
// This method must only be exposed to Super Admin users.
func (r *AuditRepository) ListAll(
	ctx context.Context,
	params AuditListParams,
) ([]*ent.AuditLog, int, error) {
	return r.list(ctx, nil, params)
}

// list applies common filters and pagination.
func (r *AuditRepository) list(
	ctx context.Context,
	conditions []predicate.AuditLog,
	params AuditListParams,
) ([]*ent.AuditLog, int, error) {
	if r.client == nil {
		return nil, 0, fmt.Errorf("audit repository has no database client")
	}

	if params.Page < 1 {
		params.Page = 1
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	if params.ActorID != nil {
		if *params.ActorID == uuid.Nil {
			return nil, 0, fmt.Errorf("valid actor ID is required")
		}
		conditions = append(conditions, auditlog.ActorIDEQ(*params.ActorID))
	}

	if params.Action != "" {
		conditions = append(conditions, auditlog.ActionEQ(params.Action))
	}

	if params.EntityType != "" {
		conditions = append(conditions, auditlog.EntityTypeEQ(params.EntityType))
	}

	if params.EntityID != "" {
		conditions = append(conditions, auditlog.EntityIDEQ(params.EntityID))
	}

	if params.From != nil {
		conditions = append(conditions, auditlog.CreatedAtGTE(*params.From))
	}

	if params.To != nil {
		conditions = append(conditions, auditlog.CreatedAtLTE(*params.To))
	}

	if params.From != nil && params.To != nil && params.From.After(*params.To) {
		return nil, 0, fmt.Errorf("from date must not be after to date")
	}

	total, err := r.client.AuditLog.Query().
		Where(conditions...).
		Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("counting audit logs: %w", err)
	}

	offset := (params.Page - 1) * params.PageSize

	logs, err := r.client.AuditLog.Query().
		Where(conditions...).
		Order(auditlog.ByCreatedAt(sql.OrderDesc())).
		Limit(params.PageSize).
		Offset(offset).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("listing audit logs: %w", err)
	}

	return logs, total, nil
}
