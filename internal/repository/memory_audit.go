package repository

import (
	"context"
	"sort"

	"github.com/cry049/pattern-platform/internal/domain"
)

type MemoryAuditRepo struct {
	store *MemoryStore
}

func NewMemoryAuditRepo(s *MemoryStore) *MemoryAuditRepo { return &MemoryAuditRepo{store: s} }

func (r *MemoryAuditRepo) Append(ctx context.Context, e *domain.AuditEntry) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	cp := *e
	r.store.audits = append(r.store.audits, &cp)
	return nil
}

func (r *MemoryAuditRepo) List(ctx context.Context, filter domain.AuditFilter) ([]*domain.AuditEntry, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.AuditEntry, 0, len(r.store.audits))
	for _, e := range r.store.audits {
		if filter.ActorID != "" && e.ActorID != filter.ActorID {
			continue
		}
		if filter.Action != "" && e.Action != filter.Action {
			continue
		}
		if filter.Resource != "" && e.Resource != filter.Resource {
			continue
		}
		if filter.ResourceID != "" && e.ResourceID != filter.ResourceID {
			continue
		}
		if !filter.From.IsZero() && e.OccurredAt.Before(filter.From) {
			continue
		}
		if !filter.To.IsZero() && e.OccurredAt.After(filter.To) {
			continue
		}
		cp := *e
		out = append(out, &cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt.After(out[j].OccurredAt) })
	paged, total := paginate(out, filter.Page, filter.PageSize)
	return paged, total, nil
}
