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
	ErrInvalidKey      = errors.New("invalid object key")
)

type LocalStorage struct {
	Root        string
	MaxBytes    int64
	AllowedMime map[string]bool
}

func NewLocalStorage(root string, maxBytes int64, allowedMime []string) (*LocalStorage, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("resolve storage root: %w", err)
	}
	cleanRoot := filepath.Clean(absRoot)
	if err := os.MkdirAll(cleanRoot, 0o755); err != nil {
		return nil, fmt.Errorf("mkdir storage root: %w", err)
	}
	allowed := make(map[string]bool, len(allowedMime))
	for _, m := range allowedMime {
		allowed[strings.TrimSpace(m)] = true
	}
	return &LocalStorage{Root: cleanRoot, MaxBytes: maxBytes, AllowedMime: allowed}, nil
}

type Stored struct {
	Key      string
	Sha256   string
	MimeType string
	Size     int64
	Path     string
}

// safePath resolves a user-supplied object key to an absolute filesystem path
// that is guaranteed to remain inside the storage root. It is the single
// boundary that every Save/Open/Stat/Delete call must pass through, so that
// the export, preview, and original-image handlers all inherit the same
// protection instead of each doing its own string filtering.
func (s *LocalStorage) safePath(key string) (string, error) {
	if key == "" {
		return "", ErrInvalidKey
	}
	cleaned := filepath.Clean(key)
	if cleaned == "." || cleaned == "" {
		return "", ErrInvalidKey
	}
	// Reject absolute paths (e.g. "/etc/passwd" on POSIX or "C:/Windows/..."
	// on Windows) before joining — otherwise Join would embed them under root
	// in surprising ways.
	if filepath.IsAbs(cleaned) {
		return "", ErrInvalidKey
	}
	// Reject Windows drive-prefixed relative paths such as "C:foo", which
	// resolve against the current directory of the named drive rather than
	// the storage root.
	if filepath.VolumeName(cleaned) != "" {
		return "", ErrInvalidKey
	}
	// Reject parent traversal. A literal ".." or any element that walks
	// above the storage root (e.g. "../secret", "a/../../secret") collapses
	// to a path that starts with ".." after Clean, so the prefix check
	// catches it. A filename like "..foo" is intentionally allowed.
	if cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", ErrInvalidKey
	}
	target := filepath.Join(s.Root, cleaned)
	// Defense in depth: re-derive the path relative to the root and confirm
	// it does not escape. This guards against any future platform-specific
	// surprise in filepath.Join.
	rel, err := filepath.Rel(s.Root, target)
	if err != nil {
		return "", ErrInvalidKey
	}
	if rel == "." {
		// "Rel" returns "." when target == root; reject because callers must
		// address a specific object, not the root directory itself.
		return "", ErrInvalidKey
	}
	if filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", ErrInvalidKey
	}
	return target, nil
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
