package concurrency_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssetConcurrentUpload_HashDedup(t *testing.T) {
	store := repository.NewMemoryStore()
	r := repository.NewMemoryAssetRepo(store)
	ctx := context.Background()

	const N = 20
	var wg sync.WaitGroup
	successCount := 0
	conflictCount := 0
	var mu sync.Mutex
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			a := &domain.Asset{
				ID: fmt.Sprintf("a-%d", i), SourceID: "src1", Title: "T", Sha256: "shared-hash",
				MimeType: "image/png", Status: domain.AssetStatusActive,
			}
			err := r.Create(ctx, a)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				successCount++
			} else if err == domain.ErrDuplicateAsset {
				conflictCount++
			}
		}(i)
	}
	wg.Wait()
	assert.Equal(t, 1, successCount)
	assert.Equal(t, N-1, conflictCount)
}

func TestSchemeConcurrentSubmit(t *testing.T) {
	store := repository.NewMemoryStore()
	r := repository.NewMemorySchemeRepo(store)
	ctx := context.Background()
	sch := &domain.Scheme{ID: "sch1", Name: "S", Status: domain.SchemeStatusDraft, Version: 1}
	require.NoError(t, r.Create(ctx, sch))

	const N = 10
	var wg sync.WaitGroup
	succ := 0
	var mu sync.Mutex
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, _ := r.Get(ctx, "sch1")
			err := s.Submit()
			if err != nil {
				return
			}
			err = r.Update(ctx, s)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				succ++
			}
		}()
	}
	wg.Wait()
	assert.Equal(t, 1, succ, "only one concurrent submit should succeed due to version conflict")
}

func TestExportIdempotencyUnderConcurrency(t *testing.T) {
	store := repository.NewMemoryStore()
	r := repository.NewMemoryExportRepo(store)
	ctx := context.Background()

	const N = 10
	var wg sync.WaitGroup
	succ := 0
	conf := 0
	var mu sync.Mutex
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			e := &domain.ExportApplication{
				ID: fmt.Sprintf("e-%d", i), SchemeID: "sch1", ApplicantID: "u1",
				Purpose: domain.ExportPurposePresentation, Status: domain.ExportStatusPending,
				ValidFrom: time.Now(), ValidUntil: time.Now().Add(time.Hour),
				IdempotencyKey: "idem-shared", CreatedAt: time.Now(), UpdatedAt: time.Now(), Version: 1,
			}
			err := r.Create(ctx, e)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				succ++
			} else if err == domain.ErrConflict {
				conf++
			}
		}(i)
	}
	wg.Wait()
	assert.Equal(t, 1, succ)
	assert.Equal(t, N-1, conf)
}

func TestExportIdempotencyUnderConcurrentCreate006(t *testing.T) {
	store := repository.NewMemoryStore()
	repo := repository.NewMemoryExportRepo(store)
	ctx := context.Background()
	const workers = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	conflicts := 0
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			err := repo.Create(ctx, &domain.ExportApplication{
				ID: fmt.Sprintf("export-006-%d", i), SchemeID: "scheme-1",
				ApplicantID: "user-1", Purpose: domain.ExportPurposeClient,
				Status: domain.ExportStatusPending, Version: 1, IdempotencyKey: "same-request",
			})
			mu.Lock()
			defer mu.Unlock()
			switch err {
			case nil:
				successes++
			case domain.ErrConflict:
				conflicts++
			default:
				t.Errorf("unexpected create error: %v", err)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if successes != 1 || conflicts != workers-1 {
		t.Fatalf("idempotency key admitted %d creates and %d conflicts", successes, conflicts)
	}
	items, total, err := repo.List(ctx, domain.ExportFilter{Page: 1, PageSize: workers})
	if err != nil {
		t.Fatalf("list exports: %v", err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("stored exports = total %d/items %d, want one", total, len(items))
	}
}
