package repository

import (
	"context"
	"sort"
	"strings"

	"github.com/cry049/pattern-platform/internal/domain"
)

type MemoryColorCardRepo struct {
	store *MemoryStore
}

func NewMemoryColorCardRepo(s *MemoryStore) *MemoryColorCardRepo {
	return &MemoryColorCardRepo{store: s}
}

func (r *MemoryColorCardRepo) Create(ctx context.Context, c *domain.ColorCard) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.cards[c.ID]; ok {
		return domain.ErrAlreadyExists
	}
	for _, existing := range r.store.cards {
		if strings.EqualFold(existing.Code, c.Code) {
			return domain.ErrConflict
		}
	}
	r.store.cards[c.ID] = cloneCard(c)
	return nil
}

func (r *MemoryColorCardRepo) Get(ctx context.Context, id string) (*domain.ColorCard, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	c, ok := r.store.cards[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneCard(c), nil
}

func (r *MemoryColorCardRepo) List(ctx context.Context, filter domain.ColorCardFilter) ([]*domain.ColorCard, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.ColorCard, 0, len(r.store.cards))
	for _, c := range r.store.cards {
		if filter.Name != "" && !strings.Contains(strings.ToLower(c.Name), strings.ToLower(filter.Name)) {
			continue
		}
		if filter.Craft != "" {
			found := false
			for _, cr := range c.Crafts {
				if cr == filter.Craft {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		out = append(out, cloneCard(c))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	paged, total := paginate(out, filter.Page, filter.PageSize)
	return paged, total, nil
}

func (r *MemoryColorCardRepo) Update(ctx context.Context, c *domain.ColorCard) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	existing, ok := r.store.cards[c.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version >= c.Version {
		return domain.ErrConflict
	}
	r.store.cards[c.ID] = cloneCard(c)
	return nil
}

func (r *MemoryColorCardRepo) Delete(ctx context.Context, id string) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, ok := r.store.cards[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.store.cards, id)
	return nil
}
