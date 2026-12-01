package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdmin5305RegisteredResourcesOnly(t *testing.T) {
	valid := []string{"/api/v1/admin/dashboard", "/api/v1/admin/tokens", "/api/v1/admin/tokens/id/disable", "/api/v1/admin/tokens/id/enable-verified", "/api/v1/admin/token-registrations/id/review", "/api/v1/admin/campaigns/id/enable-verified", "/api/v1/admin/campaigns/id/disable", "/api/v1/admin/claim/id/retry", "/api/v1/admin/claim/id/cancel", "/api/v1/admin/queue/retry", "/api/v1/admin/queue/cancel", "/api/v1/admin/campaigns/export.csv", "/api/v1/admin/canonical-audit/health", "/api/v1/admin/registrations"}
	invalid := []string{"/api/v1/admin/new-sensitive-resource", "/api/v1/admin/tokens/id/revoke-extra", "/api/v1/admin/claim/id/unlock", "/api/v1/admin/campaigns/id/delete", "/api/v1/admin/queue/unknown", "/api/v1/admin/tokens/id/foo/bar", "/api/v1/admin/tokens//disable"}
	for _, path := range valid {
		if !RoleAllowsRequest(RoleAdmin, http.MethodGet, path) {
			t.Errorf("registered route denied: %s", path)
		}
	}
	calls := 0
	handler := RoleAuthMiddleware(map[Role]string{RoleAdmin: "admin5305"}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
	for _, path := range invalid {
		if RoleAllowsRequest(RoleAdmin, http.MethodPost, path) {
			t.Errorf("unknown route allowed: %s", path)
		}
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("Authorization", "Bearer admin5305")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s: got %d", path, rec.Code)
		}
	}
	if calls != 0 {
		t.Fatalf("downstream calls: %d", calls)
	}
}
