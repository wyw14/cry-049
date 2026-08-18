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

func TestConcurrentSchemeTransitionHasSingleWinner011(t *testing.T) {
	store := repository.NewMemoryStore()
	repo := repository.NewMemorySchemeRepo(store)
	ctx := context.Background()
	base := &domain.Scheme{ID: "scheme-011", Name: "并发方案", Status: domain.SchemeStatusDraft, Version: 1}
	require.NoError(t, repo.Create(ctx, base))
	first, err := repo.Get(ctx, base.ID)
	require.NoError(t, err)
	second, err := repo.Get(ctx, base.ID)
	require.NoError(t, err)
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, candidate := range []*domain.Scheme{first, second} {
		wg.Add(1)
		go func(candidate *domain.Scheme) {
			defer wg.Done()
			<-start
			if err := candidate.Submit(); err != nil {
				results <- err
				return
			}
			results <- repo.Update(ctx, candidate)
		}(candidate)
	}
	close(start)
	wg.Wait()
	close(results)
	winners := 0
	conflicts := 0
	for err := range results {
		switch err {
		case nil:
			winners++
		case domain.ErrConflict:
			conflicts++
		default:
			t.Fatalf("unexpected transition result: %v", err)
		}
	}
	if winners != 1 || conflicts != 1 {
		t.Fatalf("winners=%d conflicts=%d, want one of each", winners, conflicts)
	}
	stored, err := repo.Get(ctx, base.ID)
	require.NoError(t, err)
	if stored.Status != domain.SchemeStatusSubmitted || stored.Version != 2 {
		t.Fatalf("stored scheme = %#v, want one submitted version", stored)
	}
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
