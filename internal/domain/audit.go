package domain

import (
	"context"
	"time"
)

type AuditAction string

const (
	AuditActionCreate    AuditAction = "create"
	AuditActionUpdate    AuditAction = "update"
	AuditActionDelete    AuditAction = "delete"
	AuditActionApprove   AuditAction = "approve"
	AuditActionReject    AuditAction = "reject"
	AuditActionExport    AuditAction = "export"
	AuditActionMerge     AuditAction = "merge"
	AuditActionDeprecate AuditAction = "deprecate"
	AuditActionRestore   AuditAction = "restore"
	AuditActionRevoke    AuditAction = "revoke"
)

type AuditEntry struct {
	ID         string      `json:"id"`
	RequestID  string      `json:"request_id"`
	ActorID    string      `json:"actor_id"`
	Action     AuditAction `json:"action"`
	Resource   string      `json:"resource"`
	ResourceID string      `json:"resource_id"`
	Detail     string      `json:"detail,omitempty"`
	OccurredAt time.Time   `json:"occurred_at"`
}

type AuditRepository interface {
	Append(ctx context.Context, e *AuditEntry) error
	List(ctx context.Context, filter AuditFilter) ([]*AuditEntry, int64, error)
}

type AuditFilter struct {
	ActorID    string
	Action     AuditAction
	Resource   string
	ResourceID string
	From       time.Time
	To         time.Time
	PageSize   int
	Page       int
}
