package domain

import (
	"context"
	"time"
)

type SourceStatus string

const (
	SourceStatusUnconfirmed SourceStatus = "unconfirmed"
	SourceStatusConfirmed   SourceStatus = "confirmed"
	SourceStatusRejected    SourceStatus = "rejected"
)

type AuthorizationScope struct {
	CommercialUse bool       `json:"commercial_use"`
	EditorialUse  bool       `json:"editorial_use"`
	InternalUse   bool       `json:"internal_use"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	Region        string     `json:"region,omitempty"`
}

type Source struct {
	ID             string             `json:"id"`
	Title          string             `json:"title"`
	AuthorName     string             `json:"author_name"`
	AuthorContact  string             `json:"author_contact,omitempty"`
	LicenseURL     string             `json:"license_url,omitempty"`
	CollectionTime time.Time          `json:"collection_time"`
	Authorization  AuthorizationScope `json:"authorization"`
	Status         SourceStatus       `json:"status"`
	Notes          string             `json:"notes,omitempty"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	Version        int                `json:"version"`
}

func (s *Source) Confirm() error {
	if s.Status == SourceStatusConfirmed {
		return ErrConflict
	}
	s.Status = SourceStatusConfirmed
	s.touch()
	return nil
}

func (s *Source) Reject() error {
	if s.Status == SourceStatusRejected {
		return ErrConflict
	}
	s.Status = SourceStatusRejected
	s.touch()
	return nil
}

func (s *Source) IsExpiredAt(t time.Time) bool {
	if s.Authorization.ExpiresAt == nil {
		return false
	}
	return t.After(*s.Authorization.ExpiresAt)
}

func (s *Source) touch() {
	s.UpdatedAt = time.Now().UTC()
	s.Version++
}

type SourceRepository interface {
	Create(ctx context.Context, s *Source) error
	Get(ctx context.Context, id string) (*Source, error)
	List(ctx context.Context, filter SourceFilter) ([]*Source, int64, error)
	Update(ctx context.Context, s *Source) error
	Delete(ctx context.Context, id string) error
}

type SourceFilter struct {
	Status   SourceStatus
	Keyword  string
	PageSize int
	Page     int
	SortBy   string
}
