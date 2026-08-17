package application

import (
	"context"
	"errors"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/google/uuid"
)

type SchemeService struct {
	schemes  SchemeRepository
	assets   AssetRepository
	sources  domain.SourceRepository
	audits   domain.AuditRepository
	risks    domain.RiskRepository
	notifier Notifier
}

type CreateSchemeInput struct {
	Name         string
	Description  string
	AssetIDs     []string
	ColorCardIDs []string
}

func NewSchemeService(
	schemes SchemeRepository,
	assets AssetRepository,
	sources domain.SourceRepository,
	audits domain.AuditRepository,
	risks domain.RiskRepository,
	notifier Notifier,
) *SchemeService {
	return &SchemeService{
		schemes:  schemes,
		assets:   assets,
		sources:  sources,
		audits:   audits,
		risks:    risks,
		notifier: notifier,
	}
}

func (s *SchemeService) Create(ctx context.Context, in CreateSchemeInput) (*domain.Scheme, error) {
	if in.Name == "" {
		return nil, domain.ErrInvalidArgument
	}
	now := time.Now().UTC()
	assetRefs := make([]domain.SchemeAssetRef, 0, len(in.AssetIDs))
	for i, aid := range in.AssetIDs {
		if aid == "" {
			continue
		}
		if err := s.validateAssetInclude(ctx, aid, now); err != nil {
			return nil, err
		}
		assetRefs = append(assetRefs, domain.SchemeAssetRef{AssetID: aid, DisplayOrder: i})
	}
	paletteRefs := make([]domain.SchemePaletteRef, 0, len(in.ColorCardIDs))
	for _, cid := range in.ColorCardIDs {
		if cid == "" {
			continue
		}
		paletteRefs = append(paletteRefs, domain.SchemePaletteRef{ColorCardID: cid})
	}
	sch := &domain.Scheme{
		ID:          "scheme-" + uuid.NewString(),
		Name:        in.Name,
		Description: in.Description,
		Status:      domain.SchemeStatusDraft,
		AssetRefs:   assetRefs,
		PaletteRefs: paletteRefs,
		CreatedAt:   now,
		UpdatedAt:   now,
		Version:     1,
	}
	if err := s.schemes.Create(ctx, sch); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionCreate, "scheme", sch.ID, "scheme created")
	return sch, nil
}

func (s *SchemeService) Get(ctx context.Context, id string) (*domain.Scheme, error) {
	return s.schemes.Get(ctx, id)
}

func (s *SchemeService) List(ctx context.Context, filter domain.SchemeFilter) ([]*domain.Scheme, int64, error) {
	return s.schemes.List(ctx, filter)
}

func (s *SchemeService) AddAsset(ctx context.Context, schemeID, assetID string) (*domain.Scheme, error) {
	sch, err := s.schemes.Get(ctx, schemeID)
	if err != nil {
		return nil, err
	}
	if sch.Status != domain.SchemeStatusDraft {
		return nil, domain.ErrInvalidTransition
	}
	if err := s.validateAssetInclude(ctx, assetID, time.Now().UTC()); err != nil {
		return nil, err
	}
	for _, ref := range sch.AssetRefs {
		if ref.AssetID == assetID {
			return nil, domain.ErrAlreadyExists
		}
	}
	order := len(sch.AssetRefs)
	sch.AssetRefs = append(sch.AssetRefs, domain.SchemeAssetRef{AssetID: assetID, DisplayOrder: order})
	sch.UpdatedAt = time.Now().UTC()
	sch.Version++
	if err := s.schemes.Update(ctx, sch); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionUpdate, "scheme", sch.ID, "asset added")
	return sch, nil
}

func (s *SchemeService) RemoveAsset(ctx context.Context, schemeID, assetID string) (*domain.Scheme, error) {
	sch, err := s.schemes.Get(ctx, schemeID)
	if err != nil {
		return nil, err
	}
	if sch.Status != domain.SchemeStatusDraft {
		return nil, domain.ErrInvalidTransition
	}
	idx := -1
	for i, ref := range sch.AssetRefs {
		if ref.AssetID == assetID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, domain.ErrNotFound
	}
	sch.AssetRefs = append(sch.AssetRefs[:idx], sch.AssetRefs[idx+1:]...)
	for i := range sch.AssetRefs {
		sch.AssetRefs[i].DisplayOrder = i
	}
	sch.UpdatedAt = time.Now().UTC()
	sch.Version++
	if err := s.schemes.Update(ctx, sch); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionUpdate, "scheme", sch.ID, "asset removed")
	return sch, nil
}

func (s *SchemeService) Submit(ctx context.Context, id string) (*domain.Scheme, error) {
	sch, err := s.schemes.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := sch.Submit(); err != nil {
		return nil, err
	}
	if err := s.schemes.Update(ctx, sch); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionUpdate, "scheme", sch.ID, "scheme submitted")
	if s.notifier != nil {
		_ = s.notifier.Notify(ctx, "email", "reviewers@pattern.local",
			"方案已提交",
			"方案 "+sch.ID+" 已提交，请审批。")
	}
	return sch, nil
}

func (s *SchemeService) Approve(ctx context.Context, id string) (*domain.Scheme, error) {
	sch, err := s.schemes.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := sch.Approve(); err != nil {
		return nil, err
	}
	if err := s.schemes.Update(ctx, sch); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionApprove, "scheme", sch.ID, "scheme approved")
	return sch, nil
}

func (s *SchemeService) Reject(ctx context.Context, id string) (*domain.Scheme, error) {
	sch, err := s.schemes.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := sch.Reject(); err != nil {
		return nil, err
	}
	if err := s.schemes.Update(ctx, sch); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionReject, "scheme", sch.ID, "scheme rejected")
	return sch, nil
}

func (s *SchemeService) Archive(ctx context.Context, id string) (*domain.Scheme, error) {
	sch, err := s.schemes.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := sch.Archive(); err != nil {
		return nil, err
	}
	if err := s.schemes.Update(ctx, sch); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionUpdate, "scheme", sch.ID, "scheme archived")
	return sch, nil
}

func (s *SchemeService) ToggleFavorite(ctx context.Context, id string) (*domain.Scheme, error) {
	sch, err := s.schemes.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	sch.ToggleFavorite()
	if err := s.schemes.Update(ctx, sch); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionUpdate, "scheme", sch.ID, "favorite toggled")
	return sch, nil
}

func (s *SchemeService) ListFavorites(ctx context.Context, userID string) ([]*domain.Scheme, error) {
	return s.schemes.ListFavorites(ctx, userID)
}

func (s *SchemeService) validateAssetInclude(ctx context.Context, assetID string, now time.Time) error {
	asset, err := s.assets.Get(ctx, assetID)
	if err != nil {
		return err
	}
	if asset.IsDeprecatedOrMerged() {
		return domain.ErrInvalidArgument
	}
	src, err := s.sources.Get(ctx, asset.SourceID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			_ = s.risks.Create(ctx, &domain.Risk{
				ID:        "risk-" + uuid.NewString(),
				Kind:      domain.RiskKindMissingSource,
				Severity:  domain.RiskSeverityCritical,
				AssetID:   asset.ID,
				SourceID:  asset.SourceID,
				Message:   "Asset references a missing source",
				CreatedAt: now,
			})
			return domain.ErrMissingSource
		}
		return err
	}
	if src.Status != domain.SourceStatusConfirmed {
		_ = s.risks.Create(ctx, &domain.Risk{
			ID:        "risk-" + uuid.NewString(),
			Kind:      domain.RiskKindIllegalReference,
			Severity:  domain.RiskSeverityCritical,
			AssetID:   asset.ID,
			SchemeID:  "",
			SourceID:  src.ID,
			Message:   "Asset source not confirmed",
			CreatedAt: now,
		})
		return domain.ErrUnconfirmedSource
	}
	if src.IsExpiredAt(now) {
		_ = s.risks.Create(ctx, &domain.Risk{
			ID:        "risk-" + uuid.NewString(),
			Kind:      domain.RiskKindAuthExpired,
			Severity:  domain.RiskSeverityCritical,
			AssetID:   asset.ID,
			SourceID:  src.ID,
			Message:   "Asset source authorization expired",
			CreatedAt: now,
		})
		return domain.ErrExpiredAuthorization
	}
	return nil
}

func (s *SchemeService) audit(ctx context.Context, action AuditAction, resource, id, detail string) error {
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
