package repository_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/platform/storage"
	"github.com/cry049/pattern-platform/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newStore() *repository.MemoryStore {
	return repository.NewMemoryStore()
}

func TestStorageRejectsParentTraversal015(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(filepath.Dir(root), "outside-015.png")
	if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
		t.Fatalf("write outside fixture: %v", err)
	}
	defer os.Remove(outside)
	store, err := storage.NewLocalStorage(root, 1024, []string{"image/png"})
	if err != nil {
		t.Fatalf("new storage: %v", err)
	}
	reader, err := store.Open(context.Background(), "../outside-015.png")
	if err == nil {
		reader.Close()
		t.Fatal("parent traversal opened a file outside the storage root")
	}
}

func TestMemoryAssetRepo_DuplicateHash(t *testing.T) {
	store := newStore()
	r := repository.NewMemoryAssetRepo(store)
	ctx := context.Background()
	a := &domain.Asset{
		ID: "a1", SourceID: "src1", Title: "T1", Sha256: "deadbeef",
		MimeType: "image/png", Status: domain.AssetStatusActive,
	}
	require.NoError(t, r.Create(ctx, a))
	dup := &domain.Asset{
		ID: "a2", SourceID: "src1", Title: "T2", Sha256: "deadbeef",
		MimeType: "image/png", Status: domain.AssetStatusActive,
	}
	err := r.Create(ctx, dup)
	assert.ErrorIs(t, err, domain.ErrDuplicateAsset)
}

func TestMemorySourceRepo_ConcurrentUpdate(t *testing.T) {
	store := newStore()
	r := repository.NewMemorySourceRepo(store)
	ctx := context.Background()
	src := &domain.Source{ID: "src1", Title: "T", Status: domain.SourceStatusUnconfirmed, Version: 1}
	require.NoError(t, r.Create(ctx, src))

	const N = 10
	var wg sync.WaitGroup
	successCount := 0
	conflictCount := 0
	var mu sync.Mutex
	// Read once outside the goroutines so all share the same starting version
	// and all attempt to write the same target version. This is the worst-case
	// concurrent-update scenario: exactly one should commit, the rest must be
	// rejected as stale.
	start := make(chan struct{})
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			// Each goroutine reads a fresh copy with the original version.
			s, err := r.Get(ctx, "src1")
			require.NoError(t, err)
			// Force the version to the next value so all goroutines target the
			// same updated version. This simulates the "all read same V, all
			// increment to V+1" race that OCC must protect against.
			s.Notes = fmt.Sprintf("update-%d", i)
			s.Version = 2
			err = r.Update(ctx, s)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				successCount++
			} else if err == domain.ErrConflict {
				conflictCount++
			}
		}(i)
	}
	close(start)
	wg.Wait()
	assert.Equal(t, 1, successCount, "only one optimistic-concurrency update should succeed")
	assert.Equal(t, N-1, conflictCount, "remaining updates must return ErrConflict")
}

func TestMemoryExportRepo_IdempotencyKey(t *testing.T) {
	store := newStore()
	r := repository.NewMemoryExportRepo(store)
	ctx := context.Background()
	e := &domain.ExportApplication{
		ID: "e1", SchemeID: "sch1", ApplicantID: "u1",
		Purpose: domain.ExportPurposePresentation, Status: domain.ExportStatusPending,
		ValidFrom: time.Now(), ValidUntil: time.Now().Add(time.Hour),
		IdempotencyKey: "idem-1", CreatedAt: time.Now(), UpdatedAt: time.Now(), Version: 1,
	}
	require.NoError(t, r.Create(ctx, e))
	e2 := &domain.ExportApplication{
		ID: "e2", SchemeID: "sch1", ApplicantID: "u1",
		Purpose: domain.ExportPurposePresentation, Status: domain.ExportStatusPending,
		ValidFrom: time.Now(), ValidUntil: time.Now().Add(time.Hour),
		IdempotencyKey: "idem-1", CreatedAt: time.Now(), UpdatedAt: time.Now(), Version: 1,
	}
	err := r.Create(ctx, e2)
	assert.ErrorIs(t, err, domain.ErrConflict)
	got, err := r.GetByIdempotencyKey(ctx, "idem-1")
	require.NoError(t, err)
	assert.Equal(t, "e1", got.ID)
}

func TestMemoryColorCardRepo_UniqueCode(t *testing.T) {
	store := newStore()
	r := repository.NewMemoryColorCardRepo(store)
	ctx := context.Background()
	c1 := &domain.ColorCard{ID: "c1", Name: "云青", Code: "CA-001", HexValue: "#000", Version: 1}
	c2 := &domain.ColorCard{ID: "c2", Name: "云青2", Code: "CA-001", HexValue: "#111", Version: 1}
	require.NoError(t, r.Create(ctx, c1))
	err := r.Create(ctx, c2)
	assert.ErrorIs(t, err, domain.ErrConflict)
}

func TestMemoryAssetRepo_SearchSimilar(t *testing.T) {
	store := newStore()
	r := repository.NewMemoryAssetRepo(store)
	ctx := context.Background()
	require.NoError(t, r.Create(ctx, &domain.Asset{ID: "a1", SourceID: "s1", Title: "T1", Sha256: "h1", Status: domain.AssetStatusActive, DominantColors: []string{"#2F4F6F", "#B0C4DE"}}))
	require.NoError(t, r.Create(ctx, &domain.Asset{ID: "a2", SourceID: "s1", Title: "T2", Sha256: "h2", Status: domain.AssetStatusActive, DominantColors: []string{"#2F4F6F"}}))
	require.NoError(t, r.Create(ctx, &domain.Asset{ID: "a3", SourceID: "s1", Title: "T3", Sha256: "h3", Status: domain.AssetStatusDraft, DominantColors: []string{"#2F4F6F"}}))

	results, err := r.SearchSimilar(ctx, []string{"#2F4F6F"}, 10)
	require.NoError(t, err)
	assert.Equal(t, 2, len(results), "draft asset should be excluded; only active returned")
}

func TestMemoryAuditRepo_List(t *testing.T) {
	store := newStore()
	r := repository.NewMemoryAuditRepo(store)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		require.NoError(t, r.Append(ctx, &domain.AuditEntry{
			ID: fmt.Sprintf("a-%d", i), ActorID: "u1", Action: domain.AuditActionCreate, Resource: "asset", ResourceID: fmt.Sprintf("asset-%d", i),
		}))
	}
	items, total, err := r.List(ctx, domain.AuditFilter{PageSize: 2, Page: 1})
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Equal(t, 2, len(items))
	items2, _, err := r.List(ctx, domain.AuditFilter{PageSize: 2, Page: 3})
	require.NoError(t, err)
	assert.Equal(t, 1, len(items2), "5 items, page=3 size=2 yields 1 remaining item")
}
