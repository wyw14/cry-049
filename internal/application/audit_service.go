package application

import (
	"context"

	"github.com/cry049/pattern-platform/internal/domain"
)

type AuditService struct {
	audits domain.AuditRepository
}

func NewAuditService(a domain.AuditRepository) *AuditService { return &AuditService{audits: a} }

func (s *AuditService) List(ctx context.Context, filter domain.AuditFilter) ([]*domain.AuditEntry, int64, error) {
	return s.audits.List(ctx, filter)
}
