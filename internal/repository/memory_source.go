package repository

import (
	"context"
	"sort"
	"strings"

	"github.com/cry049/pattern-platform/internal/domain"
)

type MemorySourceRepo struct {
	store *MemoryStore
}

func NewMemorySourceRepo(s *MemoryStore) *MemorySourceRepo { return &MemorySourceRepo{store: s} }

func (r *MemorySourceRepo) Create(ctx context.Context, s *domain.Source) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.sources[s.ID]; ok {
		return domain.ErrAlreadyExists
	}
	cp := cloneSource(s)
	r.store.sources[s.ID] = cp
	return nil
}

func (r *MemorySourceRepo) Get(ctx context.Context, id string) (*domain.Source, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	s, ok := r.store.sources[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneSource(s), nil
}

func (r *MemorySourceRepo) List(ctx context.Context, filter domain.SourceFilter) ([]*domain.Source, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Source, 0, len(r.store.sources))
	for _, s := range r.store.sources {
		if filter.Status != "" && s.Status != filter.Status {
			continue
		}
		if filter.Keyword != "" {
			if !strings.Contains(strings.ToLower(s.Title), strings.ToLower(filter.Keyword)) &&
				!strings.Contains(strings.ToLower(s.AuthorName), strings.ToLower(filter.Keyword)) {
				continue
			}
		}
		out = append(out, cloneSource(s))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	paged, total := paginate(out, filter.Page, filter.PageSize)
	return paged, total, nil
}

func (r *MemorySourceRepo) Update(ctx context.Context, s *domain.Source) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	existing, ok := r.store.sources[s.ID]
	if !ok {
		return domain.ErrNotFound
	}
	// Optimistic concurrency: caller's mutated Version is one greater than the
	// version it read at load time. We compare the server's current Version to
	// the caller's expected previous version (s.Version - 1). If a concurrent
	// update already moved the server's Version forward, the caller's stale
	// expected version is rejected.
	if existing.Version >= s.Version {
		return domain.ErrConflict
	}
	r.store.sources[s.ID] = cloneSource(s)
	return nil
}

func (r *MemorySourceRepo) Delete(ctx context.Context, id string) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.sources[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.store.sources, id)
	return nil
}
