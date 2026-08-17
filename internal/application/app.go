package application

import (
	"context"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/platform/adapter"
	"github.com/cry049/pattern-platform/internal/platform/storage"
)

type Stores struct {
	Users     domain.UserRepository
	Sources   domain.SourceRepository
	Assets    AssetRepository
	Cards     domain.ColorCardRepository
	Schemes   SchemeRepository
	Exports   domain.ExportRepository
	Risks     domain.RiskRepository
	Audits    domain.AuditRepository
	Storage   *storage.LocalStorage
	Notifier  adapter.NotificationAdapter
	Callback  adapter.CallbackAdapter
	Scheduler adapter.SchedulerAdapter
}

type AssetRepository interface {
	domain.AssetRepository
	AppendHistory(ctx context.Context, assetID, action, detail, actorID string) error
	ListHistoryPublic(ctx context.Context, assetID string) ([]AssetHistoryEntry, error)
}

type SchemeRepository interface {
	domain.SchemeRepository
}

type AssetHistoryEntry struct {
	Action   string
	Detail   string
	ActorID  string
	Occurred time.Time
}

type contextKey string

const (
	CTXRequestIDKey contextKey = "request_id"
	CTXActorKey     contextKey = "actor"
)

func RequestIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(CTXRequestIDKey).(string); ok {
		return v
	}
	return ""
}

func ActorFromContext(ctx context.Context) *domain.User {
	if v, ok := ctx.Value(CTXActorKey).(*domain.User); ok {
		return v
	}
	return nil
}

func WithActor(ctx context.Context, u *domain.User) context.Context {
	return context.WithValue(ctx, CTXActorKey, u)
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, CTXRequestIDKey, id)
}
