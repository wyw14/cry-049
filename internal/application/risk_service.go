package application

import (
	"context"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/google/uuid"
)

type RiskService struct {
	risks   domain.RiskRepository
	sources domain.SourceRepository
	assets  AssetRepository
	schemes SchemeRepository
	exports domain.ExportRepository
	audits  domain.AuditRepository
}

func NewRiskService(
	r domain.RiskRepository,
	s domain.SourceRepository,
	a AssetRepository,
	sch SchemeRepository,
	e domain.ExportRepository,
	au domain.AuditRepository,
) *RiskService {
	return &RiskService{risks: r, sources: s, assets: a, schemes: sch, exports: e, audits: au}
}

func (s *RiskService) List(ctx context.Context, filter domain.RiskFilter) ([]*domain.Risk, int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	return s.risks.List(ctx, filter)
}

func (s *RiskService) Resolve(ctx context.Context, id string) error {
	if id == "" {
		return domain.ErrInvalidArgument
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.risks.Resolve(ctx, id); err != nil {
		return err
	}
	actor := ActorFromContext(ctx)
	rid := RequestIDFromContext(ctx)
	actorID := "system"
	if actor != nil {
		actorID = actor.ID
	}
	return s.audits.Append(ctx, &domain.AuditEntry{
		ID:         "audit-" + uuid.NewString(),
		RequestID:  rid,
		ActorID:    actorID,
		Action:     AuditActionUpdate,
		Resource:   "risk",
		ResourceID: id,
		Detail:     "risk resolved",
		OccurredAt: time.Now().UTC(),
	})
}

func (s *RiskService) SweepExpiringSources(ctx context.Context, now time.Time, warnWindow time.Duration) ([]*domain.Risk, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if warnWindow < 0 {
		return nil, domain.ErrInvalidArgument
	}
	all, _, err := s.sources.List(ctx, domain.SourceFilter{PageSize: 1000})
	if err != nil {
		return nil, err
	}
	var created []*domain.Risk
	for _, src := range all {
		if err := ctx.Err(); err != nil {
			return created, err
		}
		if src == nil {
			continue
		}
		if src.Authorization.ExpiresAt == nil {
			continue
		}
		if src.Status != domain.SourceStatusConfirmed {
			continue
		}
		until := *src.Authorization.ExpiresAt
		if now.After(until) {
			continue
		}
		if until.Sub(now) <= warnWindow {
			rk := expiringSourceRisk(src.ID, now)
			if err := s.risks.Create(ctx, rk); err != nil {
				return nil, err
			}
			created = append(created, rk)
		}
	}
	return created, nil
}

func expiringSourceRisk(sourceID string, now time.Time) *domain.Risk {
	return &domain.Risk{
		ID:        "risk-exp-" + sourceID,
		Kind:      domain.RiskKindAuthExpiring,
		Severity:  domain.RiskSeverityWarning,
		SourceID:  sourceID,
		Message:   "Source authorization expiring soon",
		CreatedAt: now,
	}
}
