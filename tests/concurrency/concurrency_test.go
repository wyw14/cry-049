package concurrency_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/platform/adapter"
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

func TestSchedulerTickHonorsCanceledContext010(t *testing.T) {
	scheduler := adapter.NewLocalSchedulerAdapter()
	past := time.Now().UTC().Add(-time.Minute)
	for i := 0; i < 3; i++ {
		if _, err := scheduler.Schedule(context.Background(), past, "export.expire", "export-010"); err != nil {
			t.Fatalf("schedule event: %v", err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := scheduler.Tick(ctx, time.Now().UTC()); !errors.Is(err, context.Canceled) {
		t.Fatalf("Tick error = %v, want context cancellation", err)
	}
	events, err := scheduler.List(context.Background())
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	for _, event := range events {
		if event.Fired {
			t.Fatalf("canceled Tick marked event %s as fired", event.ID)
		}
	}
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
