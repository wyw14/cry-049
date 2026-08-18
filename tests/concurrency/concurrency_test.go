package concurrency_test

import (
	"context"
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

func TestAdapterListReturnsDetachedSnapshots008(t *testing.T) {
	ctx := context.Background()
	notifier := adapter.NewLocalNotificationAdapter()
	if _, err := notifier.Send(ctx, "email", "designer", "方案提交", "原始正文"); err != nil {
		t.Fatalf("send notification: %v", err)
	}
	notifications, err := notifier.List(ctx)
	if err != nil {
		t.Fatalf("list notifications: %v", err)
	}
	notifications[0].Body = "被页面改写"
	now := time.Now().UTC()
	if notifications[0].DeliveredAt != nil {
		*notifications[0].DeliveredAt = now.Add(24 * time.Hour)
	}

	callback := adapter.NewLocalCallbackAdapter()
	if _, err := callback.Dispatch(ctx, "asset.merged", "http://callback.local", `{"asset":"a1"}`); err != nil {
		t.Fatalf("dispatch callback: %v", err)
	}
	callbacks, err := callback.List(ctx)
	if err != nil {
		t.Fatalf("list callbacks: %v", err)
	}
	callbacks[0].Payload = "tampered"

	scheduler := adapter.NewLocalSchedulerAdapter()
	fireAt := now.Add(time.Hour)
	if _, err := scheduler.Schedule(ctx, fireAt, "export.expire", "export-1"); err != nil {
		t.Fatalf("schedule event: %v", err)
	}
	events, err := scheduler.List(ctx)
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	events[0].Payload = "tampered"
	events[0].Fired = true

	latestNotifications, _ := notifier.List(ctx)
	latestCallbacks, _ := callback.List(ctx)
	latestEvents, _ := scheduler.List(ctx)
	if latestNotifications[0].Body != "原始正文" || latestNotifications[0].DeliveredAt == nil || latestNotifications[0].DeliveredAt.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("notification snapshot leaked mutable state: %#v", latestNotifications[0])
	}
	if latestCallbacks[0].Payload != `{"asset":"a1"}` {
		t.Fatalf("callback snapshot leaked mutable state: %#v", latestCallbacks[0])
	}
	if latestEvents[0].Payload != "export-1" || latestEvents[0].Fired {
		t.Fatalf("scheduler snapshot leaked mutable state: %#v", latestEvents[0])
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
