package application

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/google/uuid"
)

type ExportService struct {
	exports   domain.ExportRepository
	schemes   SchemeRepository
	assets    AssetRepository
	sources   domain.SourceRepository
	storage   FileStorage
	audits    domain.AuditRepository
	risks     domain.RiskRepository
	notifier  Notifier
	scheduler Scheduler
}

type Scheduler interface {
	Schedule(ctx context.Context, fireAt time.Time, event string, payload string) error
}

type CreateExportInput struct {
	SchemeID       string
	ApplicantID    string
	Purpose        domain.ExportPurpose
	Notes          string
	Watermark      domain.WatermarkPolicy
	ValidFrom      time.Time
	ValidUntil     time.Time
	IdempotencyKey string
}

func NewExportService(
	exports domain.ExportRepository,
	schemes SchemeRepository,
	assets AssetRepository,
	sources domain.SourceRepository,
	storage FileStorage,
	audits domain.AuditRepository,
	risks domain.RiskRepository,
	notifier Notifier,
	scheduler Scheduler,
) *ExportService {
	return &ExportService{
		exports:   exports,
		schemes:   schemes,
		assets:    assets,
		sources:   sources,
		storage:   storage,
		audits:    audits,
		risks:     risks,
		notifier:  notifier,
		scheduler: scheduler,
	}
}

func (s *ExportService) Apply(ctx context.Context, in CreateExportInput) (*domain.ExportApplication, error) {
	if in.SchemeID == "" || in.ApplicantID == "" || in.Purpose == "" {
		return nil, domain.ErrInvalidArgument
	}
	if in.ValidUntil.Before(in.ValidFrom) {
		return nil, domain.ErrInvalidArgument
	}
	if in.IdempotencyKey != "" {
		if existing, err := s.exports.GetByIdempotencyKey(ctx, in.IdempotencyKey); err == nil && existing != nil {
			return existing, nil
		}
	}
	sch, err := s.schemes.Get(ctx, in.SchemeID)
	if err != nil {
		return nil, err
	}
	if sch.Status != domain.SchemeStatusApproved {
		return nil, domain.ErrPreconditionFailed
	}
	now := time.Now().UTC()
	if err := s.verifySchemeAssets(ctx, sch, now); err != nil {
		return nil, err
	}
	exp := &domain.ExportApplication{
		ID:             "export-" + uuid.NewString(),
		SchemeID:       in.SchemeID,
		ApplicantID:    in.ApplicantID,
		Purpose:        in.Purpose,
		Notes:          in.Notes,
		Watermark:      in.Watermark,
		Status:         domain.ExportStatusPending,
		ValidFrom:      in.ValidFrom,
		ValidUntil:     in.ValidUntil,
		IdempotencyKey: in.IdempotencyKey,
		CreatedAt:      now,
		UpdatedAt:      now,
		Version:        1,
	}
	if err := s.exports.Create(ctx, exp); err != nil {
		return nil, err
	}
	if s.scheduler != nil {
		_ = s.scheduler.Schedule(ctx, exp.ValidUntil, "export.expire", exp.ID)
	}
	_ = s.audit(ctx, AuditActionCreate, "export_application", exp.ID, "export application applied")
	return exp, nil
}

func (s *ExportService) Approve(ctx context.Context, id, reviewerID string) (*domain.ExportApplication, error) {
	exp, err := s.exports.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := exp.Approve(reviewerID, time.Now().UTC()); err != nil {
		return nil, err
	}
	if err := s.exports.Update(ctx, exp); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionApprove, "export_application", exp.ID, "export approved")
	if s.notifier != nil {
		_ = s.notifier.Notify(ctx, "email", exp.ApplicantID, "导出申请已批准", "导出申请 "+exp.ID+" 已批准")
	}
	return exp, nil
}

func (s *ExportService) Reject(ctx context.Context, id, reviewerID string) (*domain.ExportApplication, error) {
	exp, err := s.exports.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := exp.Reject(reviewerID); err != nil {
		return nil, err
	}
	if err := s.exports.Update(ctx, exp); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionReject, "export_application", exp.ID, "export rejected")
	return exp, nil
}

func (s *ExportService) Issue(ctx context.Context, id string, packagePayload []byte) (*domain.ExportApplication, error) {
	exp, err := s.exports.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	key := filepath.Join("exports", exp.ID, "package.zip")
	stored, err := s.storage.Save(ctx, key, "application/zip", int64(len(packagePayload)), bytesReader(packagePayload))
	if err != nil {
		return nil, err
	}
	if err := exp.Issue(stored.Key, time.Now().UTC()); err != nil {
		_ = s.storage.Delete(ctx, stored.Key)
		return nil, err
	}
	if err := s.exports.Update(ctx, exp); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionExport, "export_application", exp.ID, "export issued: "+stored.Key)
	return exp, nil
}

func (s *ExportService) Revoke(ctx context.Context, id string) (*domain.ExportApplication, error) {
	exp, err := s.exports.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := exp.Revoke(); err != nil {
		return nil, err
	}
	if err := s.exports.Update(ctx, exp); err != nil {
		return nil, err
	}
	_ = s.audit(ctx, AuditActionRevoke, "export_application", exp.ID, "export revoked")
	if s.notifier != nil {
		_ = s.notifier.Notify(ctx, "email", exp.ApplicantID, "导出已撤销", "导出 "+exp.ID+" 已被撤销")
	}
	return exp, nil
}

func (s *ExportService) List(ctx context.Context, filter domain.ExportFilter) ([]*domain.ExportApplication, int64, error) {
	return s.exports.List(ctx, filter)
}

func (s *ExportService) Get(ctx context.Context, id string) (*domain.ExportApplication, error) {
	return s.exports.Get(ctx, id)
}

func (s *ExportService) SweepExpired(ctx context.Context, now time.Time) ([]*domain.ExportApplication, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	expired, err := s.exports.ListExpired(ctx, now)
	if err != nil {
		return nil, err
	}
	transitioned := make([]*domain.ExportApplication, 0, len(expired))
	for _, candidate := range expired {
		if err := ctx.Err(); err != nil {
			return transitioned, err
		}
		committed, err := s.commitExpiryCandidate(ctx, candidate, now)
		if err != nil {
			return transitioned, err
		}
		if !committed {
			continue
		}
		transitioned = append(transitioned, candidate)
		if err := s.emitExpirySideEffects(ctx, candidate); err != nil {
			return transitioned, err
		}
	}
	return transitioned, nil
}

func (s *ExportService) commitExpiryCandidate(ctx context.Context, candidate *domain.ExportApplication, now time.Time) (bool, error) {
	if candidate == nil {
		return false, nil
	}
	if err := candidate.Expire(now); err != nil {
		if errors.Is(err, domain.ErrInvalidTransition) {
			return false, nil
		}
		return false, err
	}
	if err := s.exports.Update(ctx, candidate); err != nil {
		// Another sweeper committed the same version first. That worker owns the
		// audit and notification side effects, so this worker reports no transition.
		if errors.Is(err, domain.ErrConflict) {
			return false, nil
		}
		return false, fmt.Errorf("persist expired export %s: %w", candidate.ID, err)
	}
	return true, nil
}

func (s *ExportService) emitExpirySideEffects(ctx context.Context, exp *domain.ExportApplication) error {
	if err := s.audit(ctx, AuditActionUpdate, "export_application", exp.ID, "export auto-expired"); err != nil {
		return fmt.Errorf("audit expired export %s: %w", exp.ID, err)
	}
	if s.notifier == nil {
		return nil
	}
	if err := s.notifier.Notify(ctx, "email", exp.ApplicantID, "导出已过期", "导出 "+exp.ID+" 已过期"); err != nil {
		return fmt.Errorf("notify expired export %s: %w", exp.ID, err)
	}
	return nil
}

func (s *ExportService) verifySchemeAssets(ctx context.Context, sch *domain.Scheme, now time.Time) error {
	for _, ref := range sch.AssetRefs {
		asset, err := s.assets.Get(ctx, ref.AssetID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				_ = s.risks.Create(ctx, &domain.Risk{
					ID:        "risk-" + uuid.NewString(),
					Kind:      domain.RiskKindDeprecatedReference,
					Severity:  domain.RiskSeverityCritical,
					AssetID:   ref.AssetID,
					SchemeID:  sch.ID,
					Message:   "Export references missing asset",
					CreatedAt: now,
				})
				return fmt.Errorf("missing asset %s: %w", ref.AssetID, domain.ErrInvalidArgument)
			}
			return err
		}
		if asset.IsDeprecatedOrMerged() {
			_ = s.risks.Create(ctx, &domain.Risk{
				ID:        "risk-" + uuid.NewString(),
				Kind:      domain.RiskKindDeprecatedReference,
				Severity:  domain.RiskSeverityCritical,
				AssetID:   asset.ID,
				SchemeID:  sch.ID,
				Message:   "Export references deprecated asset",
				CreatedAt: now,
			})
			return domain.ErrInvalidArgument
		}
		src, err := s.sources.Get(ctx, asset.SourceID)
		if err != nil || src == nil {
			_ = s.risks.Create(ctx, &domain.Risk{
				ID:        "risk-" + uuid.NewString(),
				Kind:      domain.RiskKindMissingSource,
				Severity:  domain.RiskSeverityCritical,
				AssetID:   asset.ID,
				SchemeID:  sch.ID,
				SourceID:  asset.SourceID,
				Message:   "Export references asset with missing source",
				CreatedAt: now,
			})
			return domain.ErrMissingSource
		}
		if src.Status != domain.SourceStatusConfirmed || src.IsExpiredAt(now) {
			_ = s.risks.Create(ctx, &domain.Risk{
				ID:        "risk-" + uuid.NewString(),
				Kind:      domain.RiskKindIllegalReference,
				Severity:  domain.RiskSeverityCritical,
				AssetID:   asset.ID,
				SchemeID:  sch.ID,
				SourceID:  src.ID,
				Message:   "Export references asset with unconfirmed/expired source",
				CreatedAt: now,
			})
			return domain.ErrInvalidArgument
		}
	}
	return nil
}

func (s *ExportService) audit(ctx context.Context, action AuditAction, resource, id, detail string) error {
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

func bytesReader(b []byte) io.Reader { return bytes.NewReader(b) }
