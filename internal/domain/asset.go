package domain

import (
	"context"
	"time"
)

type AssetStatus string

const (
	AssetStatusDraft      AssetStatus = "draft"
	AssetStatusActive     AssetStatus = "active"
	AssetStatusMerged     AssetStatus = "merged"
	AssetStatusDeprecated AssetStatus = "deprecated"
)

type Asset struct {
	ID             string      `json:"id"`
	SourceID       string      `json:"source_id"`
	Title          string      `json:"title"`
	Sha256         string      `json:"sha256"`
	MimeType       string      `json:"mime_type"`
	SizeBytes      int64       `json:"size_bytes"`
	ThumbnailKey   string      `json:"thumbnail_key,omitempty"`
	OriginalKey    string      `json:"original_key"`
	DominantColors []string    `json:"dominant_colors"`
	ColorOverride  []string    `json:"color_override,omitempty"`
	Status         AssetStatus `json:"status"`
	MergedInto     *string     `json:"merged_into,omitempty"`
	Replaces       *string     `json:"replaces,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
	Version        int         `json:"version"`
}

func (a *Asset) EffectiveColors() []string {
	if len(a.ColorOverride) > 0 {
		return a.ColorOverride
	}
	return a.DominantColors
}

func (a *Asset) IsDeprecatedOrMerged() bool {
	return a.Status == AssetStatusDeprecated || a.Status == AssetStatusMerged
}

func (a *Asset) OverrideColors(colors []string) {
	a.ColorOverride = colors
	a.touch()
}

func (a *Asset) touch() {
	a.UpdatedAt = time.Now().UTC()
	a.Version++
}

func (a *Asset) Deprecate() error {
	if a.Status == AssetStatusDeprecated {
		return ErrConflict
	}
	a.Status = AssetStatusDeprecated
	a.touch()
	return nil
}

func (a *Asset) MergeInto(targetID string) error {
	if a.ID == targetID {
		return ErrInvalidArgument
	}
	if a.IsDeprecatedOrMerged() {
		return ErrConflict
	}
	a.Status = AssetStatusMerged
	a.MergedInto = &targetID
	a.touch()
	return nil
}

func (a *Asset) Activate() error {
	if a.Status == AssetStatusActive {
		return ErrConflict
	}
	a.Status = AssetStatusActive
	a.touch()
	return nil
}

type AssetRepository interface {
	Create(ctx context.Context, a *Asset) error
	Get(ctx context.Context, id string) (*Asset, error)
	GetByHash(ctx context.Context, sha256 string) (*Asset, error)
	List(ctx context.Context, filter AssetFilter) ([]*Asset, int64, error)
	Update(ctx context.Context, a *Asset) error
	Delete(ctx context.Context, id string) error
	BatchGet(ctx context.Context, ids []string) ([]*Asset, error)
	SearchSimilar(ctx context.Context, colors []string, limit int) ([]*Asset, error)
}

type AssetFilter struct {
	SourceID        string
	Status          AssetStatus
	Keyword         string
	Color           string
	PageSize        int
	Page            int
	SortBy          string
	IncludeArchived bool
}

func (f *AssetFilter) Defaults() {
	if f.PageSize <= 0 {
		f.PageSize = 20
	}
	if f.Page <= 0 {
		f.Page = 1
	}
}
