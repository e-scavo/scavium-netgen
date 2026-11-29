package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminKey4291BlocklistRejectAmbiguousKeys(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		for _, key := range []string{"a b", "a,b", "caf\u00e9", "bad\tkey", strings.Repeat("a", 129)} {
			req := httptest.NewRequest(method, "/api/v1/admin/blocklist?key_type=ip&value=127.0.0.1", strings.NewReader("{}"))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", key)
			w := httptest.NewRecorder()
			handleAdminBlocklist(nil, nil, "")(w, req)
			if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "invalid_request_key") {
				t.Errorf("%s %q: %d %s", method, key, w.Code, w.Body.String())
			}
		}
	}
}
