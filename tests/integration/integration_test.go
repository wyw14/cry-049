//go:build integration

// Package integration contains tests that require a live PostgreSQL instance.
// They are skipped by default. To run them:
//
//	go test -tags=integration ./tests/integration/...
//
// Set DATABASE_URL to point at a writable PostgreSQL database, e.g.
//
//	DATABASE_URL=postgres://pattern:pattern@localhost:5432/pattern_platform?sslmode=disable go test -tags=integration ./tests/integration/...
//
// These tests do NOT run as part of `go test ./...` and are intentionally
// isolated so that the baseline remains self-contained without a live server.
package integration

import (
	"context"
	"os"
	"testing"
)

func TestDatabaseURLSet(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL not set; skipping integration test")
	}
	ctx := context.Background()
	_ = ctx
	// Real integration tests would: open a *pgxpool.Pool, apply migrations,
	// exercise repository.Create / Get / Update against real Postgres, and
	// assert optimistic-concurrency conflicts. Left as a documented hook so
	// reviewers can wire the in-memory repository's pgx equivalent without
	// touching the core test suite.
	t.Log("integration hook ready — wire a real pool here for production CI")
}
