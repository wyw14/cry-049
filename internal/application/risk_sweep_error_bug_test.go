package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cry049/pattern-platform/internal/application"
	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/repository"
)

var errRiskPersist013 = errors.New("risk persistence unavailable")

type failingRiskRepo013 struct{ domain.RiskRepository }

func (failingRiskRepo013) Create(context.Context, *domain.Risk) error { return errRiskPersist013 }

func TestRiskSweepPropagatesPersistenceFailure013(t *testing.T) {
	store := repository.NewMemoryStore()
	sources := repository.NewMemorySourceRepo(store)
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	expires := now.Add(30 * time.Minute)
	if err := sources.Create(context.Background(), &domain.Source{
		ID: "source-013", Title: "即将到期", AuthorName: "author", Status: domain.SourceStatusConfirmed,
		Authorization:  domain.AuthorizationScope{CommercialUse: true, ExpiresAt: &expires},
		CollectionTime: now.Add(-time.Hour), Version: 1,
	}); err != nil {
		t.Fatalf("create source: %v", err)
	}
	service := application.NewRiskService(failingRiskRepo013{}, sources, nil, nil, nil, nil)
	created, err := service.SweepExpiringSources(context.Background(), now, time.Hour)
	if !errors.Is(err, errRiskPersist013) {
		t.Fatalf("Sweep error = %v, want persistence failure", err)
	}
	if len(created) != 0 {
		t.Fatalf("reported %d created risks after persistence failure", len(created))
	}
}
