package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestAdmin4254PolicyModeKeyFailClosed(t *testing.T) {
	svc := admin.NewInMemoryAdminService()
	for _, tc := range []struct {
		name, method, path, body string
		handler                  http.HandlerFunc
	}{
		{"mode", http.MethodPost, "/api/v1/admin/mode", `{"mode":"paused"}`, handleAdminSetMode(svc, nil, "")},
		{"policy_put", http.MethodPut, "/api/v1/admin/policy", `{}`, handleAdminPolicy(svc, nil, "")},
		{"policy_delete", http.MethodDelete, "/api/v1/admin/policy", "", handleAdminPolicy(svc, nil, "")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, key := range []struct {
				value string
				want  int
			}{{"", 400}, {"   ", 400}, {strings.Repeat("a", 129), 400}, {"valid4254", 503}} {
				req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
				req.Header.Set("Idempotency-Key", key.value)
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				tc.handler(rec, req)
				if rec.Code != key.want {
					t.Fatalf("key=%q status=%d want=%d body=%s", key.value, rec.Code, key.want, rec.Body.String())
				}
			}
		})
	}
	// A keyed request must not mutate policy or mode, even after an apparently valid payload.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/policy", nil)
	rec := httptest.NewRecorder()
	handleAdminPolicy(svc, nil, "")(rec, req)
	if rec.Code != 200 {
		t.Fatalf("policy read failed: %d %s", rec.Code, rec.Body.String())
	}
}

func TestAdmin4255PolicyModeLegacyAndDuplicateHeaders(t *testing.T) {
	svc := admin.NewInMemoryAdminService()
	mode := handleAdminSetMode(svc, nil, "")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/mode", strings.NewReader(`{"mode":"paused"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mode(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("legacy mode status=%d body=%s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/mode", strings.NewReader(`{"mode":"active"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Add("Idempotency-Key", "one")
	req.Header.Add("Idempotency-Key", "two")
	rec = httptest.NewRecorder()
	mode(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("duplicate keys status=%d body=%s", rec.Code, rec.Body.String())
	}
	policy := handleAdminPolicy(svc, nil, "")
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/policy", nil)
	req.Header.Set("Idempotency-Key", "read-only-key")
	rec = httptest.NewRecorder()
	policy(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("read-only policy status=%d body=%s", rec.Code, rec.Body.String())
	}
}
