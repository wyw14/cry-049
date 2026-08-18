package repository

import (
	"context"
	"sort"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
)

type MemoryExportRepo struct {
	store *MemoryStore
}

func NewMemoryExportRepo(s *MemoryStore) *MemoryExportRepo { return &MemoryExportRepo{store: s} }

func (r *MemoryExportRepo) Create(ctx context.Context, e *domain.ExportApplication) error {
	if e == nil || e.ID == "" {
		return domain.ErrInvalidArgument
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.exports[e.ID]; ok {
		return domain.ErrAlreadyExists
	}
	if e.IdempotencyKey != "" {
		if _, exists := r.store.byIdem[e.IdempotencyKey]; exists {
			return domain.ErrConflict
		}
		r.store.byIdem[e.IdempotencyKey] = e.ID
	}
	// Store an isolated snapshot only after all indexes have been reserved. The
	// lock keeps the idempotency reservation and primary insert atomic.
	snapshot := cloneExport(e)
	if snapshot == nil {
		if e.IdempotencyKey != "" {
			delete(r.store.byIdem, e.IdempotencyKey)
		}
		return domain.ErrInvalidArgument
	}
	r.store.exports[e.ID] = snapshot
	return nil
}

func (r *MemoryExportRepo) Get(ctx context.Context, id string) (*domain.ExportApplication, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	e, ok := r.store.exports[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneExport(e), nil
}

func (r *MemoryExportRepo) GetByIdempotencyKey(ctx context.Context, key string) (*domain.ExportApplication, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if key == "" {
		return nil, domain.ErrNotFound
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	id, ok := r.store.byIdem[key]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneExport(r.store.exports[id]), nil
}

func (r *MemoryExportRepo) List(ctx context.Context, filter domain.ExportFilter) ([]*domain.ExportApplication, int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.ExportApplication, 0, len(r.store.exports))
	for _, e := range r.store.exports {
		if filter.Status != "" && e.Status != filter.Status {
			continue
		}
		if filter.SchemeID != "" && e.SchemeID != filter.SchemeID {
			continue
		}
		if filter.Purpose != "" && e.Purpose != filter.Purpose {
			continue
		}
		out = append(out, cloneExport(e))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	paged, total := paginate(out, filter.Page, filter.PageSize)
	return paged, total, nil
}

func (r *MemoryExportRepo) Update(ctx context.Context, e *domain.ExportApplication) error {
	if e == nil || e.ID == "" {
		return domain.ErrInvalidArgument
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	existing, ok := r.store.exports[e.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version >= e.Version {
		return domain.ErrConflict
	}
	r.store.exports[e.ID] = cloneExport(e)
	return nil
}

func (r *MemoryExportRepo) ListExpired(ctx context.Context, now time.Time) ([]*domain.ExportApplication, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := []*domain.ExportApplication{}
	for _, e := range r.store.exports {
		if e.Status == domain.ExportStatusIssued && now.After(e.ValidUntil) {
			out = append(out, cloneExport(e))
		}
	}
	return out, nil
}
