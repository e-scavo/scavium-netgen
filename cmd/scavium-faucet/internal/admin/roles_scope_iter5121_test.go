package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Iter5121: role authorization is scoped to the admin API, including when
// callers reuse the exported predicate or middleware on a wider router.
func TestRole5121NonAdminCannotReadOutsideAdminScope(t *testing.T) {
	for _, role := range []Role{RoleViewer, RoleOperator} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			for _, path := range []string{"/", "/api/v1/claim", "/api/v1/admin", "/api/v1/administer/tokens", "/api/v1/admin-v2/audit", "/api/v1/wallet/tokens", "/api/v1/admin/../wallet/tokens", "/api/v1/admin//dashboard", "/api/v1/admin/%2e%2e/wallet", "/api/v1/admin/./dashboard", "/api/v1/admin/claim/abc?foo=bar"} {
				if RoleAllowsRequest(role, method, path) {
					t.Errorf("role %s unexpectedly allowed %s %s", role, method, path)
				}
			}
		}
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			if !RoleAllowsRequest(role, method, "/api/v1/admin/dashboard") {
				t.Errorf("role %s cannot read admin dashboard", role)
			}
		}
	}
}

func TestRole5122MiddlewareFailsClosedOutsideAdminScope(t *testing.T) {
	for _, role := range []Role{RoleViewer, RoleOperator} {
		token := "viewer"
		if role == RoleOperator {
			token = "operator"
		}
		calls := 0
		h := RoleAuthMiddleware(map[Role]string{role: token}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
		for _, path := range []string{"/api/v1/claim", "/api/v1/admin-v2/audit", "/api/v1/admin/dashboard"} {
			r := httptest.NewRequest(http.MethodGet, path, nil)
			r.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			want := http.StatusForbidden
			if path == "/api/v1/admin/dashboard" {
				want = http.StatusNoContent
			}
			if w.Code != want {
				t.Errorf("%s %s: got %d want %d", role, path, w.Code, want)
			}
		}
		if calls != 1 {
			t.Errorf("%s: %d downstream calls", role, calls)
		}
	}
}
