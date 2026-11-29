package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A keyed request must not execute a non-durable mutation, including with an empty header.
func TestBlocklist4218KeyedMutationFailsClosed(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		for _, key := range []string{"replay-key", "", "  ", strings.Repeat("a", 129)} {
			t.Run(method+"/"+key, func(t *testing.T) {
				url := "/api/v1/admin/blocklist"
				if method == http.MethodDelete {
					url += "?key_type=ip&value=203.0.113.1"
				}
				req := httptest.NewRequest(method, url, strings.NewReader(`{"key_type":"ip","value":"203.0.113.1"}`))
				req.Header["Idempotency-Key"] = []string{key}
				rec := httptest.NewRecorder()
				handleAdminBlocklist(nil, nil, "")(rec, req)
				want := http.StatusServiceUnavailable
				if strings.TrimSpace(key) == "" || len(strings.TrimSpace(key)) > 128 {
					want = http.StatusBadRequest
				}
				if rec.Code != want {
					t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
				}
				code := "blocklist_idempotency_unavailable"
				if want == http.StatusBadRequest {
					code = "invalid_request_key"
				}
				if !strings.Contains(rec.Body.String(), code) {
					t.Fatalf("unexpected response %s", rec.Body.String())
				}
			})
		}
	}
}

// Duplicate header fields must not be interpreted as a single request identity.
func TestBlocklist4221DuplicateRequestKeysRejected(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		req := httptest.NewRequest(method, "/api/v1/admin/blocklist?key_type=ip&value=203.0.113.1", strings.NewReader(`{"key_type":"ip","value":"203.0.113.1"}`))
		req.Header[http.CanonicalHeaderKey(idempotencyKeyHeader)] = []string{"first", "second"}
		rec := httptest.NewRecorder()
		handleAdminBlocklist(nil, nil, "")(rec, req)
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_request_key") {
			t.Fatalf("%s: status=%d body=%s", method, rec.Code, rec.Body.String())
		}
	}
}
