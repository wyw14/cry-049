package application

import (
	"context"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/google/uuid"
)

type SourceService struct {
	sources  domain.SourceRepository
	audits   domain.AuditRepository
	risks    domain.RiskRepository
	notifier Notifier
}

type Notifier interface {
	Notify(ctx context.Context, channel string, to string, subject string, body string) error
}

type CreateSourceInput struct {
	Title          string
	AuthorName     string
	AuthorContact  string
	LicenseURL     string
	CollectionTime time.Time
	CommercialUse  bool
	EditorialUse   bool
	InternalUse    bool
	ExpiresAt      *time.Time
	Region         string
	Notes          string
}

func NewSourceService(s domain.SourceRepository, a domain.AuditRepository, r domain.RiskRepository, n Notifier) *SourceService {
	return &SourceService{sources: s, audits: a, risks: r, notifier: n}
}

func (s *SourceService) Create(ctx context.Context, in CreateSourceInput) (*domain.Source, error) {
	if in.Title == "" || in.AuthorName == "" {
		return nil, domain.ErrInvalidArgument
	}
	if in.CollectionTime.IsZero() {
		return nil, domain.ErrInvalidArgument
	}
	status := domain.SourceStatusUnconfirmed
	if in.CommercialUse || in.EditorialUse || in.InternalUse {
		// A signed agreement implies confirmed at intake; reviewers may revert to unconfirmed.
		status = domain.SourceStatusConfirmed
	}
	src := &domain.Source{
		ID:             "src-" + uuid.NewString(),
		Title:          in.Title,
		AuthorName:     in.AuthorName,
		AuthorContact:  in.AuthorContact,
		LicenseURL:     in.LicenseURL,
		CollectionTime: in.CollectionTime,
		Authorization: domain.AuthorizationScope{
			CommercialUse: in.CommercialUse,
			EditorialUse:  in.EditorialUse,
			InternalUse:   in.InternalUse,
			ExpiresAt:     in.ExpiresAt,
			Region:        in.Region,
		},
		Status:    status,
		Notes:     in.Notes,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Version:   1,
	}
	if err := s.sources.Create(ctx, src); err != nil {
		return nil, err
	}
	if err := s.audit(ctx, AuditActionCreate, "source", src.ID, "source created"); err != nil {
		// non-fatal
		_ = err
	}
	return src, nil
}

func (s *SourceService) Get(ctx context.Context, id string) (*domain.Source, error) {
	return s.sources.Get(ctx, id)
}

func (s *SourceService) List(ctx context.Context, filter domain.SourceFilter) ([]*domain.Source, int64, error) {
	return s.sources.List(ctx, filter)
}

func (s *SourceService) Update(ctx context.Context, src *domain.Source) error {
	if err := s.sources.Update(ctx, src); err != nil {
		return err
	}
	_ = s.audit(ctx, AuditActionUpdate, "source", src.ID, "source updated")
	return nil
}

func (s *SourceService) Confirm(ctx context.Context, id string) (*domain.Source, error) {
	src, err := s.sources.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := src.Confirm(); err != nil {
		return nil, err
	}
	if err := s.sources.Update(ctx, src); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionUpdate, "source", src.ID, "source confirmed")
	return src, nil
}

func (s *SourceService) Reject(ctx context.Context, id string) (*domain.Source, error) {
	src, err := s.sources.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := src.Reject(); err != nil {
		return nil, err
	}
	if err := s.sources.Update(ctx, src); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionUpdate, "source", src.ID, "source rejected")
	return src, nil
}

func (s *SourceService) Delete(ctx context.Context, id string) error {
	if err := s.sources.Delete(ctx, id); err != nil {
		return err
	}
	_ = s.audit(ctx, AuditActionDelete, "source", id, "source deleted")
	return nil
}

func (s *SourceService) audit(ctx context.Context, action AuditAction, resource, id, detail string) error {
	actor := ActorFromContext(ctx)
	rid := RequestIDFromContext(ctx)
	actorID := "system"
	if actor != nil {
		actorID = actor.ID
	}
	return s.audits.Append(ctx, &domain.AuditEntry{
		ID:         "audit-" + uuid.NewString(),
		RequestID:  rid,
		ActorID:    actorID,
		Action:     action,
		Resource:   resource,
		ResourceID: id,
		Detail:     detail,
		OccurredAt: time.Now().UTC(),
	})
}

// AuditAction is re-exported from domain.AuditAction for convenience.
type AuditAction = domain.AuditAction

const (
	AuditActionCreate    AuditAction = domain.AuditActionCreate
	AuditActionUpdate    AuditAction = domain.AuditActionUpdate
	AuditActionDelete    AuditAction = domain.AuditActionDelete
	AuditActionApprove   AuditAction = domain.AuditActionApprove
	AuditActionReject    AuditAction = domain.AuditActionReject
	AuditActionExport    AuditAction = domain.AuditActionExport
	AuditActionMerge     AuditAction = domain.AuditActionMerge
	AuditActionDeprecate AuditAction = domain.AuditActionDeprecate
	AuditActionRestore   AuditAction = domain.AuditActionRestore
	AuditActionRevoke    AuditAction = domain.AuditActionRevoke
)
