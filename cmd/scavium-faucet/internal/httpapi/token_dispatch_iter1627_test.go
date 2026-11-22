package httpapi

import (
	"net/http/httptest"
	"testing"
)

// Regression: administrative token routing must validate the resource and
// HTTP method before probing optional token/authority capabilities. A missing
// capability must never turn malformed paths into 503 or valid wrong verbs
// into 503, nor should an empty ID reach the store.
func TestAdminTokenDispatchRoutePrecedence1627(t *testing.T) {
	h := handleAdminTokenDispatch(nil, nil, "", "/api/v1/admin/tokens/")
	cases := []struct {
		name, method, path string
		status             int
		allow              string
	}{
		{"empty-id", "PUT", "/api/v1/admin/tokens/", 404, ""},
		{"empty-leading", "POST", "/api/v1/admin/tokens//disable", 404, ""},
		{"unknown-action", "GET", "/api/v1/admin/tokens/id/unknown", 404, ""},
		{"double-separator", "POST", "/api/v1/admin/tokens/id//disable", 404, ""},
		{"extra-trailing-separator", "POST", "/api/v1/admin/tokens/id/disable//", 404, ""},
		{"update-wrong-method", "GET", "/api/v1/admin/tokens/id", 405, "PUT"},
		{"disable-wrong-method", "GET", "/api/v1/admin/tokens/id/disable", 405, "POST"},
		{"verified-wrong-method", "GET", "/api/v1/admin/tokens/id/enable-verified", 405, "POST"},
		{"update-capability-unavailable", "PUT", "/api/v1/admin/tokens/id", 503, ""},
		{"disable-capability-unavailable", "POST", "/api/v1/admin/tokens/id/disable", 503, ""},
		{"verified-capability-unavailable", "POST", "/api/v1/admin/tokens/id/enable-verified", 503, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("status=%d want=%d", w.Code, tc.status)
			}
			if got := w.Header().Get("Allow"); got != tc.allow {
				t.Fatalf("Allow=%q want=%q", got, tc.allow)
			}
		})
	}
}
