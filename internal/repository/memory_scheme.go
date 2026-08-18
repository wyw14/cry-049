package repository

import (
	"context"
	"sort"
	"strings"

	"github.com/cry049/pattern-platform/internal/domain"
)

type MemorySchemeRepo struct {
	store *MemoryStore
}

func NewMemorySchemeRepo(s *MemoryStore) *MemorySchemeRepo { return &MemorySchemeRepo{store: s} }

func (r *MemorySchemeRepo) Create(ctx context.Context, s *domain.Scheme) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.schemes[s.ID]; ok {
		return domain.ErrAlreadyExists
	}
	r.store.schemes[s.ID] = cloneScheme(s)
	return nil
}

func (r *MemorySchemeRepo) Get(ctx context.Context, id string) (*domain.Scheme, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	s, ok := r.store.schemes[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneScheme(s), nil
}

func (r *MemorySchemeRepo) List(ctx context.Context, filter domain.SchemeFilter) ([]*domain.Scheme, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Scheme, 0, len(r.store.schemes))
	for _, s := range r.store.schemes {
		if filter.Status != "" && s.Status != filter.Status {
			continue
		}
		if filter.Favorite != nil && s.Favorite != *filter.Favorite {
			continue
		}
		if filter.Keyword != "" {
			if !strings.Contains(strings.ToLower(s.Name), strings.ToLower(filter.Keyword)) {
				continue
			}
		}
		if filter.AssetID != "" {
			found := false
			for _, ref := range s.AssetRefs {
				if ref.AssetID == filter.AssetID {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		out = append(out, cloneScheme(s))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	paged, total := paginate(out, filter.Page, filter.PageSize)
	return paged, total, nil
}

func (r *MemorySchemeRepo) Update(ctx context.Context, s *domain.Scheme) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	existing, ok := r.store.schemes[s.ID]
	if !ok {
		return domain.ErrNotFound
	}
	// Optimistic concurrency: caller's mutated Version is one greater than the
	// version it read at load time. If a concurrent update already moved the
	// server's Version forward to or past the caller's target version, the
	// caller's stale view is rejected so it can re-read and retry.
	if existing.Version >= s.Version {
		return domain.ErrConflict
	}
	r.store.schemes[s.ID] = cloneScheme(s)
	return nil
}

func (r *MemorySchemeRepo) Delete(ctx context.Context, id string) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.schemes[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.store.schemes, id)
	return nil
}

func (r *MemorySchemeRepo) ListFavorites(ctx context.Context, userID string) ([]*domain.Scheme, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := []*domain.Scheme{}
	for _, s := range r.store.schemes {
		if s.Favorite {
			out = append(out, cloneScheme(s))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}
