package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminKey4289InvitationAndAllowlistRejectAmbiguousKeys(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{"invitation", handleAdminInvitations(nil, nil, "")},
		{"allowlist", handleAdminAllowlist(nil, nil, "")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for _, key := range []string{"a b", "a,b", "caf\u00e9", "bad\tkey", strings.Repeat("a", 129)} {
				req := httptest.NewRequest(http.MethodPost, "/api/v1/admin", strings.NewReader("{}"))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Idempotency-Key", key)
				w := httptest.NewRecorder()
				c.handler(w, req)
				if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "invalid_request_key") {
					t.Errorf("key %q: status %d body %s", key, w.Code, w.Body.String())
				}
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin", strings.NewReader("{}"))
			req.Header[http.CanonicalHeaderKey("Idempotency-Key")] = []string{"first", "second"}
			w := httptest.NewRecorder()
			c.handler(w, req)
			if w.Code != http.StatusBadRequest {
				t.Errorf("multiple keys: %d", w.Code)
			}
		})
	}
}
