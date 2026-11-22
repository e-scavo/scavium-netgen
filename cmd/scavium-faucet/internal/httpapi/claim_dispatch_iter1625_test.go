package httpapi

import (
	"net/http/httptest"
	"testing"
)

func TestAdminClaimDispatchInvalidActions1625(t *testing.T) {
	h := handleAdminClaimDispatch(nil, nil, "", "/api/v1/admin/claims/")
	for _, tc := range []struct {
		name, method, path string
		status             int
		allow              string
	}{
		{"empty-id", "GET", "/api/v1/admin/claims/", 404, ""},
		{"empty-leading", "GET", "/api/v1/admin/claims//retry", 404, ""},
		{"unknown-action", "GET", "/api/v1/admin/claims/abc/other", 404, ""},
		{"unknown-action-post", "POST", "/api/v1/admin/claims/abc/other", 404, ""},
		{"double-slash", "GET", "/api/v1/admin/claims/abc//retry", 404, ""},
		{"empty-action", "GET", "/api/v1/admin/claims/abc/", 404, ""},
		{"retry-wrong-method", "GET", "/api/v1/admin/claims/abc/retry", 405, "POST"},
		{"cancel-wrong-method", "GET", "/api/v1/admin/claims/abc/cancel", 405, "POST"},
		{"detail-wrong-method", "POST", "/api/v1/admin/claims/abc", 405, "GET"},
	} {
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
