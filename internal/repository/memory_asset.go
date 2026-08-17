package repository

import (
	"context"
	"sort"
	"strings"

	"github.com/cry049/pattern-platform/internal/application"
	"github.com/cry049/pattern-platform/internal/domain"
)

type MemoryAssetRepo struct {
	store *MemoryStore
}

func NewMemoryAssetRepo(s *MemoryStore) *MemoryAssetRepo { return &MemoryAssetRepo{store: s} }

func (r *MemoryAssetRepo) Create(ctx context.Context, a *domain.Asset) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	if _, exists := r.store.assets[a.ID]; exists {
		return domain.ErrAlreadyExists
	}
	if existingID, dup := r.store.byHash[a.Sha256]; dup {
		_ = existingID
		return domain.ErrDuplicateAsset
	}
	r.store.assets[a.ID] = cloneAsset(a)
	r.store.byHash[a.Sha256] = a.ID
	return nil
}

func (r *MemoryAssetRepo) Get(ctx context.Context, id string) (*domain.Asset, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	a, ok := r.store.assets[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return cloneAsset(a), nil
}

func (r *MemoryAssetRepo) GetByHash(ctx context.Context, sha256 string) (*domain.Asset, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	id, ok := r.store.byHash[sha256]
	if !ok {
		return nil, domain.ErrNotFound
	}
	a := r.store.assets[id]
	return cloneAsset(a), nil
}

func (r *MemoryAssetRepo) List(ctx context.Context, filter domain.AssetFilter) ([]*domain.Asset, int64, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Asset, 0, len(r.store.assets))
	for _, a := range r.store.assets {
		if filter.SourceID != "" && a.SourceID != filter.SourceID {
			continue
		}
		if filter.Status != "" && a.Status != filter.Status {
			continue
		}
		if !filter.IncludeArchived && (a.Status == domain.AssetStatusDeprecated || a.Status == domain.AssetStatusMerged) {
			continue
		}
		if filter.Keyword != "" {
			if !strings.Contains(strings.ToLower(a.Title), strings.ToLower(filter.Keyword)) {
				continue
			}
		}
		if filter.Color != "" && !containsColor(a.EffectiveColors(), filter.Color) {
			continue
		}
		out = append(out, cloneAsset(a))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	paged, total := paginate(out, filter.Page, filter.PageSize)
	return paged, total, nil
}

func (r *MemoryAssetRepo) Update(ctx context.Context, a *domain.Asset) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	existing, ok := r.store.assets[a.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if existing.Version >= a.Version {
		return domain.ErrConflict
	}
	r.store.assets[a.ID] = cloneAsset(a)
	return nil
}

func (r *MemoryAssetRepo) Delete(ctx context.Context, id string) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	a, ok := r.store.assets[id]
	if !ok {
		return domain.ErrNotFound
	}
	delete(r.store.assets, id)
	delete(r.store.byHash, a.Sha256)
	return nil
}

func (r *MemoryAssetRepo) BatchGet(ctx context.Context, ids []string) ([]*domain.Asset, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := make([]*domain.Asset, 0, len(ids))
	for _, id := range ids {
		if a, ok := r.store.assets[id]; ok {
			out = append(out, cloneAsset(a))
		}
	}
	return out, nil
}

func (r *MemoryAssetRepo) SearchSimilar(ctx context.Context, colors []string, limit int) ([]*domain.Asset, error) {
	if limit <= 0 {
		limit = 10
	}
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	type scored struct {
		asset *domain.Asset
		score int
	}
	var results []scored
	for _, a := range r.store.assets {
		if a.Status != domain.AssetStatusActive {
			continue
		}
		score := 0
		for _, c := range colors {
			if containsColor(a.EffectiveColors(), c) {
				score++
			}
		}
		if score > 0 {
			results = append(results, scored{asset: cloneAsset(a), score: score})
		}
	}
	sort.Slice(results, func(i, j int) bool { return results[i].score > results[j].score })
	out := make([]*domain.Asset, 0, limit)
	for i := 0; i < limit && i < len(results); i++ {
		out = append(out, results[i].asset)
	}
	return out, nil
}

func (r *MemoryAssetRepo) AppendHistory(ctx context.Context, assetID, action, detail, actorID string) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.history = append(r.store.history, &assetHistoryEntry{
		AssetID:  assetID,
		Action:   action,
		Detail:   detail,
		ActorID:  actorID,
		Occurred: timeNowUTC(),
	})
	return nil
}

func (r *MemoryAssetRepo) ListHistory(ctx context.Context, assetID string) ([]*assetHistoryEntry, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	out := []*assetHistoryEntry{}
	for _, h := range r.store.history {
		if h.AssetID == assetID {
			cp := *h
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Occurred.After(out[j].Occurred) })
	return out, nil
}

// ListHistoryPublic converts internal entries into the application-level type.
func (r *MemoryAssetRepo) ListHistoryPublic(ctx context.Context, assetID string) ([]application.AssetHistoryEntry, error) {
	entries, err := r.ListHistory(ctx, assetID)
	if err != nil {
		return nil, err
	}
	out := make([]application.AssetHistoryEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, application.AssetHistoryEntry{
			Action:   e.Action,
			Detail:   e.Detail,
			ActorID:  e.ActorID,
			Occurred: e.Occurred,
		})
	}
	return out, nil
}
