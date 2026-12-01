package httpapi

import (
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// TestAdmin5321RegisteredRoutesStayAuthorized builds its inventory directly
// from the actual route declarations, instead of copying a manually maintained
// list that can silently diverge when a new administrative handler is added.
func TestAdmin5321RegisteredRoutesStayAuthorized(t *testing.T) {
	source, err := os.ReadFile("handler.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`adminMux\.HandleFunc\("(/api/v1/admin/[^\"]+)"`)
	matches := re.FindAllStringSubmatch(string(source), -1)
	if len(matches) < 20 {
		t.Fatalf("unexpectedly small router inventory: %d", len(matches))
	}
	found := map[string]bool{}
	for _, match := range matches {
		route := match[1]
		if found[route] {
			t.Fatalf("duplicate administrative route registration: %s", route)
		}
		found[route] = true
		if strings.HasSuffix(route, "/") {
			continue
		} // subresource dispatchers checked below
		if !admin.RoleAllowsRequest(admin.RoleAdmin, http.MethodGet, route) {
			t.Errorf("registered route missing admin authorization: %s", route)
		}
	}
	for _, path := range []string{
		"/api/v1/admin/tokens/id/disable", "/api/v1/admin/tokens/id/enable-verified",
		"/api/v1/admin/token-registrations/id/review", "/api/v1/admin/campaigns/id/disable",
		"/api/v1/admin/campaigns/id/enable-verified", "/api/v1/admin/claim/id/retry",
		"/api/v1/admin/claim/id/cancel", "/api/v1/admin/claim/id",
		"/api/v1/admin/queue/retry", "/api/v1/admin/queue/cancel",
	} {
		if !admin.RoleAllowsRequest(admin.RoleAdmin, http.MethodGet, path) {
			t.Errorf("registered dynamic route missing admin authorization: %s", path)
		}
	}
	for _, path := range []string{
		"/api/v1/admin/tokens/id/unknown", "/api/v1/admin/campaigns/id/unknown",
		"/api/v1/admin/claim/id/unknown", "/api/v1/admin/not-registered",
	} {
		if admin.RoleAllowsRequest(admin.RoleAdmin, http.MethodGet, path) {
			t.Errorf("unregistered action granted: %s", path)
		}
	}
	paths := make([]string, 0, len(found))
	for path := range found {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	t.Logf("verified %d registered admin routes: %s", len(found), strings.Join(paths, ", "))
}
