package service

import (
	"context"
	"io"
	"time"

	"github.com/cry049/pattern-platform/internal/application"
	"github.com/cry049/pattern-platform/internal/platform/adapter"
	"github.com/cry049/pattern-platform/internal/platform/storage"
	"github.com/cry049/pattern-platform/internal/repository"
)

// StorageFileAdapter wraps a *storage.LocalStorage so it satisfies the
// application.FileStorage interface used by AssetService/ExportService.
type StorageFileAdapter struct {
	LS *storage.LocalStorage
}

func NewStorageFileAdapter(ls *storage.LocalStorage) *StorageFileAdapter {
	return &StorageFileAdapter{LS: ls}
}

func (s *StorageFileAdapter) Save(ctx context.Context, key string, mime string, size int64, r io.Reader) (*application.StoredFile, error) {
	stored, err := s.LS.Save(ctx, key, mime, size, r)
	if err != nil {
		return nil, err
	}
	return &application.StoredFile{
		Key:      stored.Key,
		Sha256:   stored.Sha256,
		MimeType: stored.MimeType,
		Size:     stored.Size,
		Path:     stored.Path,
	}, nil
}

func (s *StorageFileAdapter) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return s.LS.Open(ctx, key)
}

func (s *StorageFileAdapter) Delete(ctx context.Context, key string) error {
	return s.LS.Delete(ctx, key)
}

func (s *StorageFileAdapter) Stat(ctx context.Context, key string) (application.FileInfo, error) {
	info, err := s.LS.Stat(ctx, key)
	if err != nil {
		return application.FileInfo{}, err
	}
	return application.FileInfo{Size: info.Size()}, nil
}

type NotifierAdapter struct {
	A adapter.NotificationAdapter
}

func (n *NotifierAdapter) Notify(ctx context.Context, channel string, to string, subject string, body string) error {
	_, err := n.A.Send(ctx, channel, to, subject, body)
	return err
}

type SchedulerAdapter struct {
	A adapter.SchedulerAdapter
}

func (s *SchedulerAdapter) Schedule(ctx context.Context, fireAt time.Time, event string, payload string) error {
	_, err := s.A.Schedule(ctx, fireAt, event, payload)
	return err
}

var _ = repository.NewMemoryStore
