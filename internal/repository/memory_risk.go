package repository

import (
	"context"
	"sort"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
)

type MemoryRiskRepo struct {
	store *MemoryStore
}

func NewMemoryRiskRepo(s *MemoryStore) *MemoryRiskRepo { return &MemoryRiskRepo{store: s} }

func (r *MemoryRiskRepo) Create(ctx context.Context, rk *domain.Risk) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.risks[rk.ID]; ok {
		return domain.ErrAlreadyExists
	}
	cp := *rk
	r.store.risks[rk.ID] = &cp
	return nil
}

func (r *MemoryRiskRepo) List(ctx context.Context, filter domain.RiskFilter) ([]*domain.Risk, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Risk, 0, len(r.store.risks))
	for _, rk := range r.store.risks {
		if filter.Kind != "" && rk.Kind != filter.Kind {
			continue
		}
		if filter.Severity != "" && rk.Severity != filter.Severity {
			continue
		}
		if filter.Resolved != nil && rk.Resolved != *filter.Resolved {
			continue
		}
		cp := *rk
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Severity == out[j].Severity {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return severityRank(out[i].Severity) > severityRank(out[j].Severity)
	})
	paged, total := paginate(out, filter.Page, filter.PageSize)
	return paged, total, nil
}

func severityRank(s domain.RiskSeverity) int {
	switch s {
	case domain.RiskSeverityCritical:
		return 3
	case domain.RiskSeverityWarning:
		return 2
	case domain.RiskSeverityInfo:
		return 1
	default:
		return 0
	}
}

func (r *MemoryRiskRepo) Resolve(ctx context.Context, id string) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	rk, ok := r.store.risks[id]
	if !ok {
		return domain.ErrNotFound
	}
	if rk.Resolved {
		return domain.ErrConflict
	}
	now := time.Now().UTC()
	rk.Resolved = true
	rk.ResolvedAt = &now
	return nil
}
