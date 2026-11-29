package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A supplied key must never be silently ignored on a mutation lacking a
// durable receipt: a caller could otherwise retry a committed write twice.
func TestAdmin4297UnpersistedTokenMutationsRejectKeys(t *testing.T) {
	for _, tc := range []struct{ name, path string }{
		{"authority_activation", "/api/v1/admin/tokens/one/enable-verified"},
		{"registration_review", "/api/v1/admin/token-registrations/one/review"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, item := range []struct {
				keys   []string
				status int
				code   string
			}{
				{[]string{"stable-key"}, http.StatusServiceUnavailable, "admin_idempotency_unavailable"},
				{[]string{"bad,key"}, http.StatusBadRequest, "invalid_request_key"},
				{[]string{"one", "two"}, http.StatusBadRequest, "invalid_request_key"},
			} {
				req := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader("{}"))
				req.Header.Set("Content-Type", "application/json")
				for _, key := range item.keys {
					req.Header.Add("Idempotency-Key", key)
				}
				w := httptest.NewRecorder()
				if tc.name == "authority_activation" {
					handleAdminTokenDispatch(nil, nil, "", "/api/v1/admin/tokens/")(w, req)
				} else {
					handleAdminTokenRegistrationDispatch(nil, nil, "", "/api/v1/admin/token-registrations/")(w, req)
				}
				if w.Code != item.status || !strings.Contains(w.Body.String(), item.code) {
					t.Fatalf("keys=%v status=%d body=%s", item.keys, w.Code, w.Body.String())
				}
			}
		})
	}
}

func TestAdmin4298UnpersistedTokenMutationRoutingPrecedence(t *testing.T) {
	for _, tc := range []struct {
		path, prefix, method string
		registration         bool
		status               int
	}{
		{"/api/v1/admin/tokens/one/enable-verified", "/api/v1/admin/tokens/", http.MethodGet, false, http.StatusMethodNotAllowed},
		{"/api/v1/admin/token-registrations/one/review", "/api/v1/admin/token-registrations/", http.MethodGet, true, http.StatusMethodNotAllowed},
		{"/api/v1/admin/tokens/one/unknown", "/api/v1/admin/tokens/", http.MethodPost, false, http.StatusNotFound},
		{"/api/v1/admin/token-registrations/one/unknown", "/api/v1/admin/token-registrations/", http.MethodPost, true, http.StatusNotFound},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Idempotency-Key", "stable-key")
		w := httptest.NewRecorder()
		if tc.registration {
			handleAdminTokenRegistrationDispatch(nil, nil, "", tc.prefix)(w, req)
		} else {
			handleAdminTokenDispatch(nil, nil, "", tc.prefix)(w, req)
		}
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d want %d: %s", tc.method, tc.path, w.Code, tc.status, w.Body.String())
		}
	}
}
