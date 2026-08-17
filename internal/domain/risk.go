package domain

import (
	"context"
	"time"
)

type RiskKind string

const (
	RiskKindAuthExpiring        RiskKind = "auth_expiring"
	RiskKindAuthExpired         RiskKind = "auth_expired"
	RiskKindMissingSource       RiskKind = "missing_source"
	RiskKindDuplicateAsset      RiskKind = "duplicate_asset"
	RiskKindIllegalReference    RiskKind = "illegal_reference"
	RiskKindDeprecatedRef       RiskKind = "deprecated_reference"
	RiskKindDeprecatedReference          = RiskKindDeprecatedRef
)

type RiskSeverity string

const (
	RiskSeverityInfo     RiskSeverity = "info"
	RiskSeverityWarning  RiskSeverity = "warning"
	RiskSeverityCritical RiskSeverity = "critical"
)

type Risk struct {
	ID         string       `json:"id"`
	Kind       RiskKind     `json:"kind"`
	Severity   RiskSeverity `json:"severity"`
	AssetID    string       `json:"asset_id,omitempty"`
	SchemeID   string       `json:"scheme_id,omitempty"`
	SourceID   string       `json:"source_id,omitempty"`
	Message    string       `json:"message"`
	Resolved   bool         `json:"resolved"`
	CreatedAt  time.Time    `json:"created_at"`
	ResolvedAt *time.Time   `json:"resolved_at,omitempty"`
}

type RiskRepository interface {
	List(ctx context.Context, filter RiskFilter) ([]*Risk, int64, error)
	Create(ctx context.Context, r *Risk) error
	Resolve(ctx context.Context, id string) error
}

type RiskFilter struct {
	Kind     RiskKind
	Severity RiskSeverity
	Resolved *bool
	PageSize int
	Page     int
}
