package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestAdmin5132CanonicalTarget verifies that even a fully privileged bearer
// cannot bypass canonical request-target checks. Authorization and dispatch
// must agree on the exact path across proxies, for every configured role.
func TestAdmin5132CanonicalTarget(t *testing.T) {
	for _, role := range []Role{RoleAdmin, RoleOperator, RoleViewer} {
		calls := 0
		h := RoleAuthMiddleware(map[Role]string{role: "unique-credential"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
		for _, tc := range []struct {
			target string
			status int
		}{
			{"/api/v1/admin/dashboard", http.StatusNoContent},
			{"/api/v1/admin/%64ashboard", http.StatusForbidden},
			{"/api/v1/admin/dashboard%2Fsecret", http.StatusForbidden},
			{"/api/v1/admin//dashboard", http.StatusForbidden},
			{"/api/v1/admin/./dashboard", http.StatusForbidden},
			{"/api/v1/admin/dashboard/../tokens", http.StatusForbidden},
			{"/api/v1/admin/dashboard?x=1", http.StatusNoContent},
		} {
			req := httptest.NewRequest(http.MethodGet, tc.target, nil)
			req.Header.Set("Authorization", "Bearer unique-credential")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Errorf("role=%s target=%s got=%d want=%d", role, tc.target, w.Code, tc.status)
			}
		}
		if calls != 2 {
			t.Errorf("role=%s downstream calls=%d want 2", role, calls)
		}
	}
}
