// Package repository provides both PostgreSQL-backed and in-memory implementations
// of domain repositories. The in-memory implementation is the default used by tests
// so that `go test ./...` does not require a live PostgreSQL server.
package repository

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
)

type assetHistoryEntry struct {
	AssetID  string
	Action   string
	Detail   string
	ActorID  string
	Occurred time.Time
}

type MemoryStore struct {
	mu      sync.RWMutex
	users   map[string]*domain.User
	sources map[string]*domain.Source
	assets  map[string]*domain.Asset
	byHash  map[string]string
	cards   map[string]*domain.ColorCard
	schemes map[string]*domain.Scheme
	exports map[string]*domain.ExportApplication
	byIdem  map[string]string
	risks   map[string]*domain.Risk
	audits  []*domain.AuditEntry
	history []*assetHistoryEntry
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:   make(map[string]*domain.User),
		sources: make(map[string]*domain.Source),
		assets:  make(map[string]*domain.Asset),
		byHash:  make(map[string]string),
		cards:   make(map[string]*domain.ColorCard),
		schemes: make(map[string]*domain.Scheme),
		exports: make(map[string]*domain.ExportApplication),
		byIdem:  make(map[string]string),
		risks:   make(map[string]*domain.Risk),
	}
}

func cloneAsset(a *domain.Asset) *domain.Asset {
	cp := *a
	if a.DominantColors != nil {
		cp.DominantColors = append([]string(nil), a.DominantColors...)
	}
	if a.ColorOverride != nil {
		cp.ColorOverride = append([]string(nil), a.ColorOverride...)
	}
	return &cp
}
func cloneSource(s *domain.Source) *domain.Source { cp := *s; return &cp }
func cloneCard(c *domain.ColorCard) *domain.ColorCard {
	cp := *c
	if c.Crafts != nil {
		cp.Crafts = append([]domain.Craft(nil), c.Crafts...)
	}
	return &cp
}
func cloneScheme(s *domain.Scheme) *domain.Scheme {
	cp := *s
	cp.AssetRefs = cloneSchemeAssetRefs(s.AssetRefs)
	cp.PaletteRefs = cloneSchemePaletteRefs(s.PaletteRefs)
	return &cp
}

func cloneSchemeAssetRefs(refs []domain.SchemeAssetRef) []domain.SchemeAssetRef {
	if refs == nil {
		return nil
	}
	out := make([]domain.SchemeAssetRef, len(refs))
	copy(out, refs)
	return out
}

func cloneSchemePaletteRefs(refs []domain.SchemePaletteRef) []domain.SchemePaletteRef {
	if refs == nil {
		return nil
	}
	out := make([]domain.SchemePaletteRef, len(refs))
	copy(out, refs)
	return out
}
func cloneExport(e *domain.ExportApplication) *domain.ExportApplication { cp := *e; return &cp }

func pageOffset(page, size int) (int, int) {
	if size <= 0 {
		size = 20
	}
	if page <= 0 {
		page = 1
	}
	return (page - 1) * size, size
}

func paginate[T any](in []T, page, size int) ([]T, int64) {
	off, sz := pageOffset(page, size)
	total := int64(len(in))
	if off >= len(in) {
		return []T{}, total
	}
	end := off + sz
	if end > len(in) {
		end = len(in)
	}
	return in[off:end], total
}

func sortStringsAsc(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func containsColor(colors []string, target string) bool {
	target = strings.ToLower(target)
	for _, c := range colors {
		if strings.ToLower(c) == target {
			return true
		}
	}
	return false
}

var _ = context.Background
