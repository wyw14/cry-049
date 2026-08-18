package application

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/google/uuid"
)

type AssetService struct {
	assets   AssetRepository
	sources  domain.SourceRepository
	schemes  SchemeRepository
	cards    domain.ColorCardRepository
	risks    domain.RiskRepository
	audits   domain.AuditRepository
	storage  FileStorage
	notifier Notifier
}

type FileStorage interface {
	Save(ctx context.Context, key string, mime string, size int64, r io.Reader) (*StoredFile, error)
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	Stat(ctx context.Context, key string) (FileInfo, error)
}

type StoredFile struct {
	Key      string
	Sha256   string
	MimeType string
	Size     int64
	Path     string
}

type storedObjectGuard struct {
	storage   FileStorage
	key       string
	committed bool
}

func newStoredObjectGuard(storage FileStorage, stored *StoredFile) (*storedObjectGuard, error) {
	if storage == nil || stored == nil || stored.Key == "" {
		return nil, fmt.Errorf("invalid stored object: %w", domain.ErrInvalidArgument)
	}
	return &storedObjectGuard{storage: storage, key: stored.Key}, nil
}

func (g *storedObjectGuard) Commit() {
	g.committed = true
}

func (g *storedObjectGuard) Rollback(ctx context.Context) error {
	if g == nil || g.committed {
		return nil
	}
	// Metadata persistence can fail because the request was canceled. Cleanup
	// must still get an independent, bounded lifetime or the file is leaked.
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	return g.storage.Delete(cleanupCtx, g.key)
}

type FileInfo struct {
	Size int64
}

type UploadAssetInput struct {
	SourceID       string
	Title          string
	Filename       string
	MimeType       string
	Data           []byte
	Colors         []string
	OverrideColors []string
	ActorID        string
	IdempotencyKey string
}

func NewAssetService(
	assets AssetRepository,
	sources domain.SourceRepository,
	schemes SchemeRepository,
	cards domain.ColorCardRepository,
	risks domain.RiskRepository,
	audits domain.AuditRepository,
	storage FileStorage,
	notifier Notifier,
) *AssetService {
	return &AssetService{
		assets:   assets,
		sources:  sources,
		schemes:  schemes,
		cards:    cards,
		risks:    risks,
		audits:   audits,
		storage:  storage,
		notifier: notifier,
	}
}

func (s *AssetService) Upload(ctx context.Context, in UploadAssetInput) (asset *domain.Asset, err error) {
	if in.SourceID == "" || in.Title == "" {
		return nil, domain.ErrInvalidArgument
	}
	if len(in.Data) == 0 {
		return nil, domain.ErrInvalidArgument
	}
	if _, err := s.sources.Get(ctx, in.SourceID); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidArgument
		}
		return nil, err
	}
	hash := sha256.Sum256(in.Data)
	sha := hex.EncodeToString(hash[:])
	if existing, err := s.assets.GetByHash(ctx, sha); err == nil && existing != nil {
		_ = s.risks.Create(ctx, &domain.Risk{
			ID:        "risk-" + uuid.NewString(),
			Kind:      domain.RiskKindDuplicateAsset,
			Severity:  domain.RiskSeverityWarning,
			AssetID:   existing.ID,
			SourceID:  existing.SourceID,
			Message:   fmt.Sprintf("Duplicate upload rejected; existing asset %s", existing.ID),
			CreatedAt: time.Now().UTC(),
		})
		return nil, domain.ErrDuplicateAsset
	}
	key := storageKey(in.Filename, sha)
	stored, err := s.storage.Save(ctx, key, in.MimeType, int64(len(in.Data)), bytes.NewReader(in.Data))
	if err != nil {
		return nil, err
	}
	guard, err := newStoredObjectGuard(s.storage, stored)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cleanupErr := guard.Rollback(ctx); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("remove uncommitted upload %q: %w", stored.Key, cleanupErr))
			asset = nil
		}
	}()
	colors := in.Colors
	if len(colors) == 0 {
		colors = extractColors(in.Data)
	}
	asset = &domain.Asset{
		ID:             "asset-" + uuid.NewString(),
		SourceID:       in.SourceID,
		Title:          in.Title,
		Sha256:         sha,
		MimeType:       stored.MimeType,
		SizeBytes:      stored.Size,
		OriginalKey:    stored.Key,
		ThumbnailKey:   thumbnailKey(stored.Key),
		DominantColors: colors,
		ColorOverride:  in.OverrideColors,
		Status:         domain.AssetStatusDraft,
		CreatedAt:      time.Now().UTC(),
		UpdatedAt:      time.Now().UTC(),
		Version:        1,
	}
	if err := s.assets.Create(ctx, asset); err != nil {
		return nil, err
	}
	guard.Commit()
	_ = s.assets.AppendHistory(ctx, asset.ID, "create", "uploaded", in.ActorID)
	_ = s.audit(ctx, AuditActionCreate, "asset", asset.ID, "asset uploaded")
	return asset, nil
}

func (s *AssetService) Get(ctx context.Context, id string) (*domain.Asset, error) {
	return s.assets.Get(ctx, id)
}

func (s *AssetService) List(ctx context.Context, filter domain.AssetFilter) ([]*domain.Asset, int64, error) {
	filter.Defaults()
	return s.assets.List(ctx, filter)
}

func (s *AssetService) OverrideColors(ctx context.Context, id string, colors []string, actorID string) (*domain.Asset, error) {
	a, err := s.assets.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	a.OverrideColors(colors)
	if err := s.assets.Update(ctx, a); err != nil {
		return nil, err
	}
	_ = s.assets.AppendHistory(ctx, id, "update", "color override", actorID)
	_ = s.audit(ctx, AuditActionUpdate, "asset", id, "colors overridden")
	return a, nil
}

func (s *AssetService) Activate(ctx context.Context, id string, actorID string) (*domain.Asset, error) {
	a, err := s.assets.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := a.Activate(); err != nil {
		return nil, err
	}
	if err := s.assets.Update(ctx, a); err != nil {
		return nil, err
	}
	_ = s.assets.AppendHistory(ctx, id, "update", "activated", actorID)
	_ = s.audit(ctx, AuditActionUpdate, "asset", id, "asset activated")
	return a, nil
}

func (s *AssetService) Deprecate(ctx context.Context, id, actorID string) (*domain.Asset, error) {
	a, err := s.assets.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := a.Deprecate(); err != nil {
		return nil, err
	}
	if err := s.assets.Update(ctx, a); err != nil {
		return nil, err
	}
	_ = s.assets.AppendHistory(ctx, id, "deprecate", "deprecated", actorID)
	_ = s.audit(ctx, AuditActionDeprecate, "asset", id, "asset deprecated")
	return a, nil
}

func (s *AssetService) Merge(ctx context.Context, sourceID, targetID, actorID string) (*domain.Asset, error) {
	if sourceID == targetID {
		return nil, domain.ErrInvalidArgument
	}
	src, err := s.assets.Get(ctx, sourceID)
	if err != nil {
		return nil, err
	}
	tgt, err := s.assets.Get(ctx, targetID)
	if err != nil {
		return nil, err
	}
	if tgt.IsDeprecatedOrMerged() {
		return nil, domain.ErrInvalidArgument
	}
	if err := src.MergeInto(targetID); err != nil {
		return nil, err
	}
	if err := s.assets.Update(ctx, src); err != nil {
		return nil, err
	}
	// Re-target all schemes pointing at the merged-away asset so references
	// remain traceable. We re-fetch each scheme right before update to avoid
	// losing concurrent writes (optimistic concurrency).
	schemes, _, err := s.schemes.List(ctx, domain.SchemeFilter{AssetID: sourceID, PageSize: 1000})
	if err != nil {
		return nil, err
	}
	for _, sch := range schemes {
		latest, err := s.schemes.Get(ctx, sch.ID)
		if err != nil {
			continue
		}
		for i, ref := range latest.AssetRefs {
			if ref.AssetID == sourceID {
				latest.AssetRefs[i].AssetID = targetID
			}
		}
		latest.UpdatedAt = time.Now().UTC()
		latest.Version = latest.Version + 1
		_ = s.schemes.Update(ctx, latest)
		_ = s.audit(ctx, AuditActionMerge, "scheme", latest.ID, "asset references retargeted during merge")
	}
	_ = s.assets.AppendHistory(ctx, sourceID, "merge", fmt.Sprintf("merged into %s", targetID), actorID)
	_ = s.assets.AppendHistory(ctx, targetID, "merge", fmt.Sprintf("absorbed %s", sourceID), actorID)
	_ = s.audit(ctx, AuditActionMerge, "asset", sourceID, fmt.Sprintf("merged into %s", targetID))
	return src, nil
}

func (s *AssetService) Replace(ctx context.Context, oldID, newID, actorID string) (*domain.Asset, error) {
	old, err := s.assets.Get(ctx, oldID)
	if err != nil {
		return nil, err
	}
	newA, err := s.assets.Get(ctx, newID)
	if err != nil {
		return nil, err
	}
	if old.IsDeprecatedOrMerged() {
		return nil, domain.ErrConflict
	}
	if newA.IsDeprecatedOrMerged() {
		return nil, domain.ErrInvalidArgument
	}
	old.Replaces = &newID
	newA.Replaces = &oldID
	if err := s.assets.Update(ctx, old); err != nil {
		return nil, err
	}
	if err := s.assets.Update(ctx, newA); err != nil {
		return nil, err
	}
	_ = s.assets.AppendHistory(ctx, oldID, "update", fmt.Sprintf("replaced by %s", newID), actorID)
	_ = s.audit(ctx, AuditActionUpdate, "asset", oldID, fmt.Sprintf("replaced by %s", newID))
	return old, nil
}

func (s *AssetService) History(ctx context.Context, assetID string) ([]AssetHistoryEntry, error) {
	return s.assets.ListHistoryPublic(ctx, assetID)
}

func (s *AssetService) SearchSimilar(ctx context.Context, colors []string, limit int) ([]*domain.Asset, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.assets.SearchSimilar(ctx, colors, limit)
}

func (s *AssetService) audit(ctx context.Context, action AuditAction, resource, id, detail string) error {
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

func storageKey(filename, sha string) string {
	ext := filepath.Ext(filename)
	short := sha[:8]
	return fmt.Sprintf("assets/%s/%s%s", short, sha, ext)
}

func thumbnailKey(key string) string {
	ext := filepath.Ext(key)
	base := strings.TrimSuffix(key, ext)
	return base + "_thumb" + ext
}

// extractColors is a deterministic offline stand-in for color extraction.
// It maps a tiny subset of bytes to a fixed palette, which is enough to
// demonstrate the workflow without external dependencies.
func extractColors(data []byte) []string {
	if len(data) == 0 {
		return []string{"#000000"}
	}
	palette := []string{"#2F4F6F", "#B0C4DE", "#1A2B3C", "#1B4F72", "#5DADE2"}
	idx := int(data[0]) % len(palette)
	idx2 := int(data[len(data)-1]) % len(palette)
	if idx == idx2 {
		return []string{palette[idx]}
	}
	return []string{palette[idx], palette[idx2]}
}
