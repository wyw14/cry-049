package application_test

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/cry049/pattern-platform/internal/application"
	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/repository"
)

type failingAssetRepo012 struct{ application.AssetRepository }

func (failingAssetRepo012) GetByHash(context.Context, string) (*domain.Asset, error) {
	return nil, domain.ErrNotFound
}

func (failingAssetRepo012) Create(context.Context, *domain.Asset) error { return domain.ErrConflict }

type trackingStorage012 struct {
	application.FileStorage
	deleted []string
}

func (s *trackingStorage012) Save(context.Context, string, string, int64, io.Reader) (*application.StoredFile, error) {
	return &application.StoredFile{Key: "assets/cleanup-012.png", Sha256: "hash-012", MimeType: "image/png", Size: 3}, nil
}

func (s *trackingStorage012) Delete(_ context.Context, key string) error {
	s.deleted = append(s.deleted, key)
	return nil
}

func TestUploadRemovesStoredObjectWhenRepositoryCreateFails012(t *testing.T) {
	store := repository.NewMemoryStore()
	sources := repository.NewMemorySourceRepo(store)
	audits := repository.NewMemoryAuditRepo(store)
	source := &domain.Source{ID: "source-012", Title: "可追溯来源", AuthorName: "author", Status: domain.SourceStatusConfirmed, CollectionTime: time.Now().UTC(), Version: 1}
	if err := sources.Create(context.Background(), source); err != nil {
		t.Fatalf("create source: %v", err)
	}
	storage := &trackingStorage012{}
	service := application.NewAssetService(failingAssetRepo012{}, sources, nil, nil, nil, audits, storage, nil)
	_, err := service.Upload(context.Background(), application.UploadAssetInput{
		SourceID: "source-012", Title: "失败上传", Filename: "cleanup.png", MimeType: "image/png", Data: []byte("abc"), ActorID: "user-012",
	})
	if err != domain.ErrConflict {
		t.Fatalf("Upload error = %v, want repository conflict", err)
	}
	if len(storage.deleted) != 1 || storage.deleted[0] != "assets/cleanup-012.png" {
		t.Fatalf("stored object cleanup = %#v, want one deleted key", storage.deleted)
	}
}
