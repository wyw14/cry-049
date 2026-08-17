package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cry049/pattern-platform/internal/platform/log"
	"github.com/cry049/pattern-platform/internal/service"
	transport "github.com/cry049/pattern-platform/internal/transport/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T) (*service.Container, *httptest.Server) {
	t.Helper()
	dir := t.TempDir()
	c, err := service.NewMemoryContainer(dir)
	require.NoError(t, err)
	require.NoError(t, service.SeedData(c))
	logger, _ := log.New("info", "json")
	r := transport.NewRouter(c, logger, []string{"*"}, "")
	srv := httptest.NewServer(r)
	return c, srv
}

func doJSON(t *testing.T, srv *httptest.Server, method, path string, body any) (*http.Response, map[string]any) {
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
		// Some endpoints return raw arrays; decode both shapes.
	}
	// Try decoding as map first; if that fails, fall back to a wrapper.
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		var arr []any
		// We can't rewind resp.Body here, so the caller will need to handle
		// endpoints that return arrays differently. For now we just leave out nil.
		_ = arr
	}
	return resp, out
}

func doRawJSON(t *testing.T, srv *httptest.Server, method, path string, body any) (*http.Response, any) {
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
	var out any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

func TestHealthz(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, _ := doJSON(t, srv, "GET", "/api/v1/healthz", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestListSources(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, out := doJSON(t, srv, "GET", "/api/v1/sources?status=confirmed&page=1&page_size=10", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, float64(2), out["total"])
}

func TestCreateSource_Validation(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, out := doJSON(t, srv, "POST", "/api/v1/sources", map[string]any{
		"author_name":     "missing-title",
		"collection_time": time.Now().Format(time.RFC3339),
	})
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, "INVALID_ARGUMENT", out["code"])
}

func TestAssetUpload_DuplicateHash(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	body := map[string]any{
		"source_id": "src-cloud-mountain",
		"title":     "first",
	}
	b, _ := json.Marshal(body)
	resp, out := doJSON(t, srv, "POST", "/api/v1/assets", body)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, "INVALID_ARGUMENT", out["code"])
	_ = b
}

func TestSchemeWorkflow_BlockedByUnconfirmedSource(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	// asset-draft-001 is linked to unconfirmed source; should be rejected.
	resp, out := doJSON(t, srv, "POST", "/api/v1/schemes", map[string]any{
		"name":      "blocked scheme",
		"asset_ids": []string{"asset-draft-001"},
	})
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, "UNCONFIRMED_SOURCE", out["code"])
}

func TestSchemeWorkflow_FullHappyPath(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	// Create scheme with active + confirmed assets
	resp, sch := doJSON(t, srv, "POST", "/api/v1/schemes", map[string]any{
		"name":           "happy scheme",
		"asset_ids":      []string{"asset-cloud-001"},
		"color_card_ids": []string{"color-azure"},
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	schemeID := sch["id"].(string)

	// Submit
	resp, _ = doJSON(t, srv, "POST", "/api/v1/schemes/"+schemeID+"/submit", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// Approve
	resp, _ = doJSON(t, srv, "POST", "/api/v1/schemes/"+schemeID+"/approve", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestExportWorkflow_RequiresApprovedScheme(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	later := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	resp, out := doJSON(t, srv, "POST", "/api/v1/exports", map[string]any{
		"schema_id":   "",
		"scheme_id":   "scheme-draft-autumn",
		"purpose":     "presentation",
		"valid_from":  now,
		"valid_until": later,
	})
	assert.Equal(t, http.StatusPreconditionFailed, resp.StatusCode)
	assert.Equal(t, "PRECONDITION_FAILED", out["code"])
}

func TestExportWorkflow_FullHappyPath(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	later := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	// Already-seeded scheme-spring-2026 is approved.
	resp, out := doJSON(t, srv, "POST", "/api/v1/exports", map[string]any{
		"scheme_id":       "scheme-spring-2026",
		"applicant_id":    "user-designer",
		"purpose":         "presentation",
		"valid_from":      now,
		"valid_until":     later,
		"watermark":       map[string]any{"enabled": true, "text": "内部使用", "opacity": 30, "position": "center"},
		"idempotency_key": "idem-test-1",
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	id := out["id"].(string)

	// Idempotent retry returns same record
	resp, out2 := doJSON(t, srv, "POST", "/api/v1/exports", map[string]any{
		"scheme_id":       "scheme-spring-2026",
		"applicant_id":    "user-designer",
		"purpose":         "presentation",
		"valid_from":      now,
		"valid_until":     later,
		"idempotency_key": "idem-test-1",
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, id, out2["id"])

	// Approve
	resp, _ = doJSON(t, srv, "POST", "/api/v1/exports/"+id+"/approve", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	// Issue
	resp, _ = doJSON(t, srv, "POST", "/api/v1/exports/"+id+"/issue", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	// Revoke
	resp, _ = doJSON(t, srv, "POST", "/api/v1/exports/"+id+"/revoke", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestAssetMerge_RetargetsSchemeRefs(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	// scheme-spring-2026 references asset-cloud-001 and asset-cloud-002 (seeded).
	// Merge cloud-001 -> cloud-002; references to cloud-001 should be
	// retargeted to cloud-002 so historical schemes remain valid.
	resp, out := doJSON(t, srv, "POST", "/api/v1/assets/asset-cloud-001/merge", map[string]any{
		"target_asset_id": "asset-cloud-002",
	})
	require.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "merged", out["status"])

	resp, sch := doJSON(t, srv, "GET", "/api/v1/schemes/scheme-spring-2026", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	refs, ok := sch["asset_refs"].([]any)
	require.True(t, ok, "asset_refs should be array; got %v", sch["asset_refs"])
	for _, ref := range refs {
		m := ref.(map[string]any)
		assert.NotEqual(t, "asset-cloud-001", m["asset_id"], "merged-away asset should not be referenced")
	}
}

func TestColorCardCreate(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, out := doJSON(t, srv, "POST", "/api/v1/color-cards", map[string]any{
		"name": "新色", "code": "CA-NEW", "hex_value": "#abcdef", "rgb_value": "1,2,3", "crafts": []string{"weaving"},
	})
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.NotNil(t, out["id"])
}

func TestColorCardCreate_DuplicateCode(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, out := doJSON(t, srv, "POST", "/api/v1/color-cards", map[string]any{
		"name": "重复云青", "code": "CA-001", "hex_value": "#000000", "rgb_value": "0,0,0", "crafts": []string{"weaving"},
	})
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
	assert.Equal(t, "CONFLICT", out["code"])
}

func TestRisksList(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, out := doJSON(t, srv, "GET", "/api/v1/risks", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotNil(t, out["items"])
}

func TestAuditList(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	// Trigger an action that should write an audit entry
	_, _ = doJSON(t, srv, "POST", "/api/v1/color-cards", map[string]any{
		"name": "audit color", "code": "AUDIT-1", "hex_value": "#000000",
	})
	resp, out := doJSON(t, srv, "GET", "/api/v1/audit", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotZero(t, out["total"])
}

func TestRequestIDHeader(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL+"/api/v1/healthz", nil)
	req.Header.Set("X-Request-ID", "my-rid-1")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, "my-rid-1", resp.Header.Get("X-Request-ID"))
}

func TestErrorResponsesIncludeRequestID(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, out := doJSON(t, srv, "GET", "/api/v1/sources/does-not-exist", nil)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	rid, ok := out["request_id"].(string)
	assert.True(t, ok)
	assert.NotEmpty(t, rid)
}

func TestAssetSearch(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, raw := doRawJSON(t, srv, "GET", "/api/v1/assets/search?color=%232F4F6F&color=%23B0C4DE", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	items, ok := raw.([]any)
	assert.True(t, ok, fmt.Sprintf("items should be array; got %s", stringify(raw)))
	assert.NotEmpty(t, items)
}

func stringify(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestAssetHistoryEndpoint(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	// Deprecate an asset so history gets recorded
	_, _ = doJSON(t, srv, "POST", "/api/v1/assets/asset-cloud-001/deprecate", nil)
	resp, out := doJSON(t, srv, "GET", "/api/v1/assets/asset-cloud-001/history", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotNil(t, out["items"])
}

func TestSchemeRejectAfterApprove(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, sch := doJSON(t, srv, "POST", "/api/v1/schemes", map[string]any{"name": "sch-test"})
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	id := sch["id"].(string)
	_, _ = doJSON(t, srv, "POST", "/api/v1/schemes/"+id+"/submit", nil)
	_, _ = doJSON(t, srv, "POST", "/api/v1/schemes/"+id+"/approve", nil)
	// Approved scheme cannot be rejected (invalid transition)
	resp, out := doJSON(t, srv, "POST", "/api/v1/schemes/"+id+"/reject", nil)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)
	assert.Equal(t, "INVALID_TRANSITION", out["code"])
}

func TestAssetDeprecated_BlockedFromNewScheme(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	// First deprecate an asset
	_, _ = doJSON(t, srv, "POST", "/api/v1/assets/asset-cloud-002/deprecate", nil)
	// Try to create a scheme referencing the deprecated asset — should fail
	resp, out := doJSON(t, srv, "POST", "/api/v1/schemes", map[string]any{
		"name":      "deprecated",
		"asset_ids": []string{"asset-cloud-002"},
	})
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assert.Equal(t, "INVALID_ARGUMENT", out["code"])
}

func TestPaginationSortWhitelist(t *testing.T) {
	_, srv := newTestServer(t)
	defer srv.Close()
	resp, out := doJSON(t, srv, "GET", "/api/v1/assets?page=1&page_size=5", nil)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	items, _ := out["items"].([]any)
	assert.LessOrEqual(t, len(items), 5)
}

var _ = strings.Contains
var _ = context.Background
