package domain

import (
	"context"
	"time"
)

type ExportPurpose string

const (
	ExportPurposePresentation  ExportPurpose = "presentation"
	ExportPurposeManufacturing ExportPurpose = "manufacturing"
	ExportPurposeClient        ExportPurpose = "client"
	ExportPurposeArchive       ExportPurpose = "archive"
)

type WatermarkPolicy struct {
	Enabled  bool   `json:"enabled"`
	Text     string `json:"text,omitempty"`
	Opacity  int    `json:"opacity,omitempty"`
	Position string `json:"position,omitempty"`
}

type ExportStatus string

const (
	ExportStatusPending  ExportStatus = "pending"
	ExportStatusApproved ExportStatus = "approved"
	ExportStatusRejected ExportStatus = "rejected"
	ExportStatusExpired  ExportStatus = "expired"
	ExportStatusRevoked  ExportStatus = "revoked"
	ExportStatusIssued   ExportStatus = "issued"
)

type ExportApplication struct {
	ID             string          `json:"id"`
	SchemeID       string          `json:"scheme_id"`
	ApplicantID    string          `json:"applicant_id"`
	ReviewerID     string          `json:"reviewer_id,omitempty"`
	Purpose        ExportPurpose   `json:"purpose"`
	Notes          string          `json:"notes,omitempty"`
	Watermark      WatermarkPolicy `json:"watermark"`
	Status         ExportStatus    `json:"status"`
	ValidFrom      time.Time       `json:"valid_from"`
	ValidUntil     time.Time       `json:"valid_until"`
	IssuedAt       *time.Time      `json:"issued_at,omitempty"`
	PackageKey     string          `json:"package_key,omitempty"`
	IdempotencyKey string          `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	Version        int             `json:"version"`
}

func (e *ExportApplication) touch() {
	e.UpdatedAt = time.Now().UTC()
	e.Version++
}

func (e *ExportApplication) Approve(reviewerID string, now time.Time) error {
	if e.Status != ExportStatusPending {
		return ErrInvalidTransition
	}
	if now.After(e.ValidUntil) {
		return ErrExpiredAuthorization
	}
	e.Status = ExportStatusApproved
	e.ReviewerID = reviewerID
	issued := now
	e.IssuedAt = &issued
	e.touch()
	return nil
}

func (e *ExportApplication) Reject(reviewerID string) error {
	if e.Status != ExportStatusPending {
		return ErrInvalidTransition
	}
	e.Status = ExportStatusRejected
	e.ReviewerID = reviewerID
	e.touch()
	return nil
}

func (e *ExportApplication) Issue(packageKey string, now time.Time) error {
	if e.Status != ExportStatusApproved {
		return ErrInvalidTransition
	}
	e.Status = ExportStatusIssued
	e.PackageKey = packageKey
	e.touch()
	return nil
}

func (e *ExportApplication) Revoke() error {
	if e.Status != ExportStatusIssued && e.Status != ExportStatusApproved {
		return ErrInvalidTransition
	}
	e.Status = ExportStatusRevoked
	e.touch()
	return nil
}

func (e *ExportApplication) Expire(now time.Time) error {
	if e.Status == ExportStatusIssued && now.After(e.ValidUntil) {
		e.Status = ExportStatusExpired
		e.touch()
		return nil
	}
	return ErrInvalidTransition
}

func (e *ExportApplication) IsExpired(now time.Time) bool {
	return e.Status != ExportStatusExpired && now.After(e.ValidUntil)
}

type ExportRepository interface {
	Create(ctx context.Context, a *ExportApplication) error
	Get(ctx context.Context, id string) (*ExportApplication, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*ExportApplication, error)
	List(ctx context.Context, filter ExportFilter) ([]*ExportApplication, int64, error)
	Update(ctx context.Context, a *ExportApplication) error
	ListExpired(ctx context.Context, now time.Time) ([]*ExportApplication, error)
}

type ExportFilter struct {
	Status   ExportStatus
	SchemeID string
	Purpose  ExportPurpose
	PageSize int
	Page     int
}
