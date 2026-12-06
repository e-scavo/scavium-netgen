package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// A newly registered admin route must be deliberately added to the role
// inventory before an administrator credential can authorize its dispatch.
// This also verifies that the predicate continues to recognize the current
// static and action routes served by the real HTTP router.
func TestAdmin5307RegisteredHTTPRouteContract(t *testing.T) {
	paths := []string{
		"/api/v1/admin/whoami", "/api/v1/admin/dashboard", "/api/v1/admin/canonical-alerts", "/api/v1/admin/canonical-alerts/summary",
		"/api/v1/admin/canonical-audit/health", "/api/v1/admin/runtime", "/api/v1/admin/wallet",
		"/api/v1/admin/tokens", "/api/v1/admin/token-registrations", "/api/v1/admin/queue",
		"/api/v1/admin/metrics", "/api/v1/admin/metrics/prometheus", "/api/v1/admin/claims",
		"/api/v1/admin/faucet/mode", "/api/v1/admin/policy", "/api/v1/admin/blocklist",
		"/api/v1/admin/campaigns", "/api/v1/admin/campaigns/export.csv", "/api/v1/admin/invitations",
		"/api/v1/admin/allowlist", "/api/v1/admin/audit", "/api/v1/admin/tokens/example/disable",
		"/api/v1/admin/tokens/example/enable-verified", "/api/v1/admin/token-registrations/example/review",
		"/api/v1/admin/campaigns/example/disable", "/api/v1/admin/campaigns/example/enable-verified",
		"/api/v1/admin/claim/example/retry", "/api/v1/admin/claim/example/cancel",
		"/api/v1/admin/queue/retry", "/api/v1/admin/queue/cancel",
	}
	for _, path := range paths {
		if !admin.RoleAllowsRequest(admin.RoleAdmin, http.MethodGet, path) {
			t.Errorf("registered route denied: %s", path)
		}
	}
	// Verify a real router never dispatches an unknown future resource to a
	// privileged admin handler, regardless of bearer validity.
	handler := NewHandler(Dependencies{AdminToken: "admin5307", AdminService: admin.NewInMemoryAdminService()})
	for _, path := range []string{"/api/v1/admin/not-registered", "/api/v1/admin/tokens/example/authorize", "/api/v1/admin/campaigns/example/erase"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer admin5307")
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Errorf("%s: expected 403, got %d", path, rr.Code)
		}
	}
}
