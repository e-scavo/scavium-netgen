package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// The real admin router must retain the authorization predicate's method
// restrictions, even when a new handler is added under the admin namespace.
func TestAdmin5302UnsupportedMethodAndPathParameter(t *testing.T) {
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{admin.RoleAdmin: "admin5302"}})
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodTrace, "/api/v1/admin/tokens", http.StatusForbidden},
		{"PROPFIND", "/api/v1/admin/tokens", http.StatusForbidden},
		{http.MethodOptions, "/api/v1/admin/tokens", http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/tokens;param=x", http.StatusForbidden},
		{http.MethodGet, "/api/v1/admin/tokens", http.StatusOK},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer admin5302")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s: got %d want %d response=%s", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
}
