package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestRegistrationReviewPath1620 prevents malformed empty path segments from
// being normalized into a different registration ID before authorization.
func TestRegistrationReviewPath1620(t *testing.T) {
	handler := handleAdminTokenRegistrationDispatch(nil, nil, "", "/api/v1/admin/token-registrations/")
	for _, tc := range []struct {
		name, path, method string
		status             int
		allow              string
	}{
		{"empty-id", "/api/v1/admin/token-registrations//review", http.MethodPost, 404, ""},
		{"leading-empty-id", "/api/v1/admin/token-registrations//abc/review", http.MethodPost, 404, ""},
		{"extra-trailing-slash", "/api/v1/admin/token-registrations/abc/review//", http.MethodPost, 404, ""},
		{"extra-segment", "/api/v1/admin/token-registrations/abc/review/extra", http.MethodPost, 404, ""},
		{"unsupported-method", "/api/v1/admin/token-registrations/abc/review", http.MethodGet, 405, "POST"},
		{"unavailable-service", "/api/v1/admin/token-registrations/abc/review", http.MethodPost, 503, ""},
		{"optional-trailing-slash", "/api/v1/admin/token-registrations/abc/review/", http.MethodPost, 503, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
			if rec.Code != tc.status {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.status, rec.Body.String())
			}
			if got := rec.Header().Get("Allow"); got != tc.allow {
				t.Fatalf("Allow=%q want=%q", got, tc.allow)
			}
		})
	}
}
