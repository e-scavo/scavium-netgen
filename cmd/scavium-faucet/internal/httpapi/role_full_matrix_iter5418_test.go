package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// Iter5418 checks access-denied decisions against the real HTTP router for
// every statically registered administration endpoint. It intentionally
// sends no privileged writes, and makes no assumption about application
// readiness for the routes for which the role is already authorized.
func TestAdmin5418RouteRoleDenialMatrix(t *testing.T) {
	src, err := os.ReadFile("handler.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`adminMux\.HandleFunc\("(/api/v1/admin/[^\"]+)"`)
	matches := re.FindAllStringSubmatch(string(src), -1)
	routes := map[string]bool{}
	for _, m := range matches {
		path := m[1]
		if strings.HasSuffix(path, "/") {
			continue
		}
		routes[path] = true
	}
	if len(routes) < 15 {
		t.Fatalf("unexpected number of concrete admin routes: %d", len(routes))
	}
	for _, dynamic := range []string{
		"/api/v1/admin/claim/example", "/api/v1/admin/claim/example/retry",
		"/api/v1/admin/claim/example/cancel", "/api/v1/admin/tokens/example/disable",
		"/api/v1/admin/tokens/example/enable-verified", "/api/v1/admin/campaigns/example/disable",
		"/api/v1/admin/campaigns/example/enable-verified",
		"/api/v1/admin/token-registrations/example/review", "/api/v1/admin/queue/retry",
		"/api/v1/admin/queue/cancel",
	} {
		routes[dynamic] = true
	}
	paths := make([]string, 0, len(routes))
	for p := range routes {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "adm5418", admin.RoleViewer: "viewer5418", admin.RoleOperator: "operator5418",
	}})
	roles := []struct {
		role  admin.Role
		token string
	}{{admin.RoleAdmin, "adm5418"}, {admin.RoleViewer, "viewer5418"}, {admin.RoleOperator, "operator5418"}}
	checked := 0
	for _, path := range paths {
		for _, role := range roles {
			for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodOptions, http.MethodTrace} {
				if admin.RoleAllowsRequest(role.role, method, path) {
					continue
				}
				req := httptest.NewRequest(method, path, nil)
				req.Header.Set("Authorization", "Bearer "+role.token)
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != http.StatusForbidden {
					t.Fatalf("role=%s method=%s path=%s: HTTP %d, want forbidden", role.role, method, path, rec.Code)
				}
				checked++
			}
		}
	}
	if checked < 100 {
		t.Fatalf("too few denied cases: %d", checked)
	}
	t.Logf("checked %d denied requests over %d routes and 3 roles", checked, len(paths))
}
