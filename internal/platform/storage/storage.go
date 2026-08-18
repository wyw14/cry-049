package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrUnsupportedMime = errors.New("unsupported mime type")
	ErrTooLarge        = errors.New("file too large")
	ErrNotFound        = errors.New("object not found")
	ErrInvalidKey      = errors.New("invalid storage key")
)

type LocalStorage struct {
	Root        string
	MaxBytes    int64
	AllowedMime map[string]bool
}

func NewLocalStorage(root string, maxBytes int64, allowedMime []string) (*LocalStorage, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir storage root: %w", err)
	}
	allowed := make(map[string]bool, len(allowedMime))
	for _, m := range allowedMime {
		allowed[strings.TrimSpace(m)] = true
	}
	return &LocalStorage{Root: root, MaxBytes: maxBytes, AllowedMime: allowed}, nil
}

type Stored struct {
	Key      string
	Sha256   string
	MimeType string
	Size     int64
	Path     string
}

func (s *LocalStorage) Save(ctx context.Context, key string, mime string, size int64, r io.Reader) (*Stored, error) {
	if !s.AllowedMime[mime] {
		return nil, ErrUnsupportedMime
	}
	if size > s.MaxBytes {
		return nil, ErrTooLarge
	}
	dst, err := s.safePath(key)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return nil, fmt.Errorf("mkdir: %w", err)
	}
	f, err := os.Create(dst)
	if err != nil {
		return nil, fmt.Errorf("create file: %w", err)
	}
	defer f.Close()
	h := sha256.New()
	w := io.MultiWriter(f, h)
	n, err := io.Copy(w, r)
	if err != nil {
		_ = os.Remove(dst)
		return nil, fmt.Errorf("write: %w", err)
	}
	if n != size {
		_ = os.Remove(dst)
		return nil, fmt.Errorf("size mismatch: wrote %d, expected %d", n, size)
	}
	return &Stored{
		Key:      key,
		Sha256:   hex.EncodeToString(h.Sum(nil)),
		MimeType: mime,
		Size:     n,
		Path:     dst,
	}, nil
}

func (s *LocalStorage) Open(_ context.Context, key string) (io.ReadCloser, error) {
	p, err := s.safePath(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return f, nil
}

func (s *LocalStorage) Stat(_ context.Context, key string) (os.FileInfo, error) {
	p, err := s.safePath(key)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return info, nil
}

func (s *LocalStorage) Delete(_ context.Context, key string) error {
	p, err := s.safePath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *LocalStorage) safePath(key string) (string, error) {
	if key == "" || filepath.IsAbs(key) {
		return "", ErrInvalidKey
	}
	root, err := filepath.Abs(s.Root)
	if err != nil {
		return "", fmt.Errorf("resolve storage root: %w", err)
	}
	candidate, err := filepath.Abs(filepath.Join(root, key))
	if err != nil {
		return "", fmt.Errorf("resolve storage key: %w", err)
	}
	rel, err := filepath.Rel(root, candidate)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", ErrInvalidKey
	}
	return candidate, nil
}
