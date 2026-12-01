package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A reusable authorization predicate must not turn a privileged credential into
// a permit for unrelated wallet, public, future, or noncanonical endpoints.
func TestRole5296AdminScopeAndCanonicality(t *testing.T) {
	for _, path := range []string{"/", "/api/v1/claim", "/api/v1/admin", "/api/v1/admin-v2/audit", "/api/v1/admin/../wallet", "/api/v1/admin//tokens", "/api/v1/admin/%2e%2e/wallet", "/api/v1/admin/./tokens", "/api/v1/admin/tokens?x=1", "/api/v1/admin/a\\b"} {
		if RoleAllowsRequest(RoleAdmin, http.MethodGet, path) {
			t.Errorf("admin grant escaped scope: %q", path)
		}
	}
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
		if !RoleAllowsRequest(RoleAdmin, method, "/api/v1/admin/tokens") {
			t.Errorf("admin denied %s", method)
		}
	}
	calls := 0
	h := RoleAuthMiddleware(map[Role]string{RoleAdmin: "admin5296"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
	for _, path := range []string{"/api/v1/claim", "/api/v1/admin-v2/audit", "/api/v1/admin/tokens"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer admin5296")
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		want := http.StatusForbidden
		if path == "/api/v1/admin/tokens" {
			want = http.StatusNoContent
		}
		if out.Code != want {
			t.Errorf("%q: status %d want %d", path, out.Code, want)
		}
	}
	if calls != 1 {
		t.Fatalf("downstream calls=%d want 1", calls)
	}
}
