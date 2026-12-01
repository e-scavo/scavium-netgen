package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Semicolon path parameters are normalized differently by reverse proxies;
// neither a direct predicate nor the full middleware may authorize them.
func TestRole5301SemicolonPathSegmentsFailClosed(t *testing.T) {
	for _, role := range []Role{RoleAdmin, RoleOperator, RoleViewer} {
		for _, path := range []string{"/api/v1/admin/tokens;foo=bar", "/api/v1/admin/;tokens", "/api/v1/admin/claim/id;admin/retry", "/api/v1/admin/tokens;a=1/b"} {
			if RoleAllowsRequest(role, http.MethodGet, path) {
				t.Errorf("role %s permitted %q", role, path)
			}
		}
	}
	calls := 0
	h := RoleAuthMiddleware(map[Role]string{RoleAdmin: "admin5301"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
	for _, path := range []string{"/api/v1/admin/tokens;param=x", "/api/v1/admin/claim;admin/id"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer admin5301")
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		if out.Code != http.StatusForbidden {
			t.Errorf("%q status %d", path, out.Code)
		}
	}
	if calls != 0 {
		t.Fatalf("called handler %d times", calls)
	}
}
