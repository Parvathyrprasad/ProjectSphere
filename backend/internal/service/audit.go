package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/repository"
)

// AuditService handles audit log business logic.
type AuditService struct {
	repository *repository.AuditRepository
}

// AuditListResult represents a paginated audit log response.
type AuditListResult struct {
	AuditLogs []*ent.AuditLog `json:"audit_logs"`
	Total     int             `json:"total"`
	Page      int             `json:"page"`
	PageSize  int             `json:"page_size"`
}

// NewAuditService creates an AuditService.
func NewAuditService(
	auditRepository *repository.AuditRepository,
) *AuditService {
	return &AuditService{
		repository: auditRepository,
	}
}

// ListTenant retrieves audit logs for one tenant.
func (s *AuditService) ListTenant(
	ctx context.Context,
	tenantID uuid.UUID,
	params repository.AuditListParams,
) (*AuditListResult, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("audit repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	return s.listResult(func() ([]*ent.AuditLog, int, error) {
		return s.repository.ListTenant(ctx, tenantID, params)
	}, params)
}

// ListAll retrieves platform-wide audit logs.
// This method is intended for Super Admin access only.
func (s *AuditService) ListAll(
	ctx context.Context,
	params repository.AuditListParams,
) (*AuditListResult, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("audit repository is not configured")
	}

	return s.listResult(func() ([]*ent.AuditLog, int, error) {
		return s.repository.ListAll(ctx, params)
	}, params)
}

func (s *AuditService) listResult(
	list func() ([]*ent.AuditLog, int, error),
	params repository.AuditListParams,
) (*AuditListResult, error) {
	if params.Page < 1 {
		params.Page = 1
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	logs, total, err := list()
	if err != nil {
		return nil, fmt.Errorf("listing audit logs: %w", err)
	}

	return &AuditListResult{
		AuditLogs: logs,
		Total:     total,
		Page:      params.Page,
		PageSize:  params.PageSize,
	}, nil
}
