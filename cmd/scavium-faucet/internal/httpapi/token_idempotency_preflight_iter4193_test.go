package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestToken4193UnsupportedKeyedUpdateFailsClosed(t *testing.T) {
	h := handleAdminTokenDispatch(admin.NewInMemoryAdminService(), nil, "", "/api/v1/admin/tokens/")
	for _, key := range []string{"key4193", ""} {
		req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/tokens/token4193", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h(rec, req)
		wantCode, wantText := http.StatusServiceUnavailable, "token_update_idempotency_unavailable"
		if key == "" {
			wantCode, wantText = http.StatusBadRequest, "invalid_request_key"
		}
		if rec.Code != wantCode || !strings.Contains(rec.Body.String(), wantText) {
			t.Fatalf("key=%q: %d %s", key, rec.Code, rec.Body.String())
		}
	}
}

func TestToken4194MultipleDisableKeysRejected(t *testing.T) {
	h := handleAdminTokenDispatch(admin.NewInMemoryAdminService(), nil, "", "/api/v1/admin/tokens/")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens/token4194/disable", nil)
	req.Header.Add("Idempotency-Key", "first")
	req.Header.Add("Idempotency-Key", "second")
	rec := httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_request_key") {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}
