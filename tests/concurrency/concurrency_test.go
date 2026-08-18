package concurrency_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cry049/pattern-platform/internal/domain"
	"github.com/cry049/pattern-platform/internal/platform/log"
	"github.com/cry049/pattern-platform/internal/repository"
	"github.com/cry049/pattern-platform/internal/service"
	transport "github.com/cry049/pattern-platform/internal/transport/http"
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

func newHTTPTestServer009(t *testing.T) (*service.Container, *httptest.Server) {
	t.Helper()
	dir := t.TempDir()
	c, err := service.NewMemoryContainer(dir)
	require.NoError(t, err)
	require.NoError(t, service.SeedData(c))
	logger, _ := log.New("info", "json")
	r := transport.NewRouter(c, logger, []string{"*"}, "")
	return c, httptest.NewServer(r)
}

func doJSON009(t *testing.T, srv *httptest.Server, method, path string, body any) (*http.Response, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		buf.Write(b)
	}
	req, err := http.NewRequest(method, srv.URL+path, &buf)
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-User-ID", "user-admin")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	var out map[string]any
	if strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		_ = json.NewDecoder(resp.Body).Decode(&out)
	}
	return resp, out
}

func TestWrappedDomainErrorKeepsStableHTTPCode009(t *testing.T) {
	c, srv := newHTTPTestServer009(t)
	defer srv.Close()
	scheme := &domain.Scheme{
		ID: "scheme-error-009", Name: "待导出的方案", Status: domain.SchemeStatusApproved,
		AssetRefs: []domain.SchemeAssetRef{{AssetID: "missing-asset-009", DisplayOrder: 0}},
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), Version: 1,
	}
	require.NoError(t, c.Stores.Schemes.Create(t.Context(), scheme))
	resp, body := doJSON009(t, srv, http.MethodPost, "/api/v1/exports", map[string]any{
		"scheme_id": scheme.ID, "purpose": "client", "valid_from": time.Now().UTC(),
		"valid_until": time.Now().UTC().Add(time.Hour),
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d body=%v, want 400", resp.StatusCode, body)
	}
	if body["code"] != "INVALID_ARGUMENT" {
		t.Fatalf("code = %v body=%v, want stable INVALID_ARGUMENT", body["code"], body)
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
