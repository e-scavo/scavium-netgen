package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestToken4204CreateKeyFailsClosed(t *testing.T) {
	h := handleAdminTokens(admin.NewInMemoryAdminService(), nil, "")
	for _, tc := range []struct {
		values []string
		code   int
		marker string
	}{
		{[]string{"request4204"}, http.StatusServiceUnavailable, "token_create_idempotency_unavailable"},
		{[]string{""}, http.StatusBadRequest, "invalid_request_key"},
		{[]string{" ", "request4204"}, http.StatusBadRequest, "invalid_request_key"},
		{[]string{strings.Repeat("a", 129)}, http.StatusBadRequest, "invalid_request_key"},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		for _, v := range tc.values {
			req.Header.Add("Idempotency-Key", v)
		}
		rec := httptest.NewRecorder()
		h(rec, req)
		if rec.Code != tc.code || !strings.Contains(rec.Body.String(), tc.marker) {
			t.Fatalf("values=%q: %d %s", tc.values, rec.Code, rec.Body.String())
		}
	}
}

func TestToken4205DisableEmptyKeyFailsClosed(t *testing.T) {
	h := handleAdminTokenDispatch(admin.NewInMemoryAdminService(), nil, "", "/api/v1/admin/tokens/")
	for _, key := range []string{"", " ", "\t"} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tokens/token4205/disable", nil)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_request_key") {
			t.Fatalf("key=%q: %d %s", key, rec.Code, rec.Body.String())
		}
	}
}
