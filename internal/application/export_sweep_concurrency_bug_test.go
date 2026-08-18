package application_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cry049/pattern-platform/internal/application"
	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/repository"
)

type synchronizedExportRepo016 struct {
	domain.ExportRepository
	entered chan struct{}
	release chan struct{}
}

func (r *synchronizedExportRepo016) ListExpired(ctx context.Context, now time.Time) ([]*domain.ExportApplication, error) {
	items, err := r.ExportRepository.ListExpired(ctx, now)
	if err != nil {
		return nil, err
	}
	r.entered <- struct{}{}
	select {
	case <-r.release:
		return items, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type countingNotifier016 struct {
	calls atomic.Int32
}

func (n *countingNotifier016) Notify(context.Context, string, string, string, string) error {
	n.calls.Add(1)
	return nil
}

func TestConcurrentExpiryEmitsSideEffectsOnce016(t *testing.T) {
	ctx := context.Background()
	store := repository.NewMemoryStore()
	baseExports := repository.NewMemoryExportRepo(store)
	audits := repository.NewMemoryAuditRepo(store)
	now := time.Now().UTC()
	exp := &domain.ExportApplication{
		ID: "export-016", SchemeID: "scheme-016", ApplicantID: "user-016",
		Status: domain.ExportStatusIssued, ValidFrom: now.Add(-2 * time.Hour),
		ValidUntil: now.Add(-time.Hour), CreatedAt: now.Add(-3 * time.Hour),
		UpdatedAt: now.Add(-2 * time.Hour), Version: 1,
	}
	if err := baseExports.Create(ctx, exp); err != nil {
		t.Fatalf("create export: %v", err)
	}
	syncRepo := &synchronizedExportRepo016{
		ExportRepository: baseExports,
		entered:          make(chan struct{}, 2),
		release:          make(chan struct{}),
	}
	notifier := &countingNotifier016{}
	service := application.NewExportService(syncRepo, nil, nil, nil, nil, audits, nil, notifier, nil)

	var wg sync.WaitGroup
	results := make(chan int, 2)
	errs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			items, err := service.SweepExpired(ctx, now)
			results <- len(items)
			errs <- err
		}()
	}
	<-syncRepo.entered
	<-syncRepo.entered
	close(syncRepo.release)
	wg.Wait()
	close(results)
	close(errs)

	totalTransitions := 0
	for count := range results {
		totalTransitions += count
	}
	for err := range errs {
		if err != nil {
			t.Fatalf("SweepExpired error: %v", err)
		}
	}
	if totalTransitions != 1 {
		t.Fatalf("successful expiry transitions = %d, want 1", totalTransitions)
	}
	if got := notifier.calls.Load(); got != 1 {
		t.Fatalf("expiry notifications = %d, want 1", got)
	}
	entries, total, err := audits.List(ctx, domain.AuditFilter{ResourceID: exp.ID})
	if err != nil {
		t.Fatalf("list audits: %v", err)
	}
	if total != 1 || len(entries) != 1 {
		t.Fatalf("expiry audits = %d/%d, want exactly one", total, len(entries))
	}
	stored, err := baseExports.Get(ctx, exp.ID)
	if err != nil {
		t.Fatalf("reload export: %v", err)
	}
	if stored.Status != domain.ExportStatusExpired || stored.Version != 2 {
		t.Fatalf("stored export = %#v, want one expired transition", stored)
	}
}
