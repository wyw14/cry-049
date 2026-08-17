package domain

import (
	"context"
	"time"
)

type SchemeStatus string

const (
	SchemeStatusDraft     SchemeStatus = "draft"
	SchemeStatusSubmitted SchemeStatus = "submitted"
	SchemeStatusApproved  SchemeStatus = "approved"
	SchemeStatusRejected  SchemeStatus = "rejected"
	SchemeStatusArchived  SchemeStatus = "archived"
)

type SchemeAssetRef struct {
	AssetID      string `json:"asset_id"`
	DisplayOrder int    `json:"display_order"`
}

type SchemePaletteRef struct {
	ColorCardID string `json:"color_card_id"`
}

type Scheme struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Status      SchemeStatus       `json:"status"`
	AssetRefs   []SchemeAssetRef   `json:"asset_refs"`
	PaletteRefs []SchemePaletteRef `json:"palette_refs"`
	Favorite    bool               `json:"favorite"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	Version     int                `json:"version"`
}

func (s *Scheme) touch() {
	s.UpdatedAt = time.Now().UTC()
	s.Version++
}

func (s *Scheme) Submit() error {
	if s.Status != SchemeStatusDraft {
		return ErrInvalidTransition
	}
	s.Status = SchemeStatusSubmitted
	s.touch()
	return nil
}

func (s *Scheme) Approve() error {
	if s.Status != SchemeStatusSubmitted {
		return ErrInvalidTransition
	}
	s.Status = SchemeStatusApproved
	s.touch()
	return nil
}

func (s *Scheme) Reject() error {
	if s.Status != SchemeStatusSubmitted {
		return ErrInvalidTransition
	}
	s.Status = SchemeStatusRejected
	s.touch()
	return nil
}

func (s *Scheme) Archive() error {
	if s.Status == SchemeStatusArchived {
		return ErrConflict
	}
	s.Status = SchemeStatusArchived
	s.touch()
	return nil
}

func (s *Scheme) CanIncludeAsset(a *Asset, src *Source, now time.Time) error {
	if a.IsDeprecatedOrMerged() {
		return ErrInvalidArgument
	}
	if src.Status != SourceStatusConfirmed {
		return ErrUnconfirmedSource
	}
	if src.IsExpiredAt(now) {
		return ErrExpiredAuthorization
	}
	return nil
}

func (s *Scheme) ToggleFavorite() {
	s.Favorite = !s.Favorite
	s.touch()
}

type SchemeRepository interface {
	Create(ctx context.Context, s *Scheme) error
	Get(ctx context.Context, id string) (*Scheme, error)
	List(ctx context.Context, filter SchemeFilter) ([]*Scheme, int64, error)
	Update(ctx context.Context, s *Scheme) error
	Delete(ctx context.Context, id string) error
	ListFavorites(ctx context.Context, userID string) ([]*Scheme, error)
}

type SchemeFilter struct {
	Status   SchemeStatus
	Keyword  string
	Favorite *bool
	AssetID  string
	PageSize int
	Page     int
	SortBy   string
}
