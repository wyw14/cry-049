package repository

import (
	"context"

	"github.com/cry049/pattern-platform/internal/domain"
)

type MemoryUserRepo struct {
	store *MemoryStore
}

func NewMemoryUserRepo(s *MemoryStore) *MemoryUserRepo { return &MemoryUserRepo{store: s} }

var _ = timeNowUTC

func (r *MemoryUserRepo) Get(ctx context.Context, id string) (*domain.User, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	u, ok := r.store.users[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	cp := *u
	return &cp, nil
}

func (r *MemoryUserRepo) List(ctx context.Context) ([]*domain.User, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.User, 0, len(r.store.users))
	for _, u := range r.store.users {
		cp := *u
		out = append(out, &cp)
	}
	return out, nil
}

func (r *MemoryUserRepo) Upsert(ctx context.Context, u *domain.User) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = timeNowUTC()
	}
	cp := *u
	r.store.users[u.ID] = &cp
	return nil
}
