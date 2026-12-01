package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRole5129ReadResourceMatrix(t *testing.T) {
	allowed := []string{
		"/api/v1/admin/dashboard", "/api/v1/admin/canonical-alerts", "/api/v1/admin/canonical-alerts/summary",
		"/api/v1/admin/canonical-audit/health", "/api/v1/admin/runtime", "/api/v1/admin/wallet",
		"/api/v1/admin/tokens", "/api/v1/admin/token-registrations",
		"/api/v1/admin/queue",
		"/api/v1/admin/metrics", "/api/v1/admin/metrics/prometheus", "/api/v1/admin/claims",
		"/api/v1/admin/claim/claim_1", "/api/v1/admin/faucet/mode", "/api/v1/admin/policy",
		"/api/v1/admin/blocklist", "/api/v1/admin/campaigns", "/api/v1/admin/campaigns/export.csv", "/api/v1/admin/invitations", "/api/v1/admin/allowlist",
		"/api/v1/admin/audit",
	}
	denied := []string{
		// Iter5418: 5314 removed read grants for mutation-only dynamic paths.
		"/api/v1/admin/tokens/token_1", "/api/v1/admin/token-registrations/reg_1",
		"/api/v1/admin/queue/claim_1", "/api/v1/admin/campaigns/camp_1",
		"/api/v1/admin/secret-future", "/api/v1/admin/tokens/token_1/private-key",
		"/api/v1/admin/claim/claim_1/retry", "/api/v1/admin/campaigns/camp_1/private",
		"/api/v1/admin/tokens/", "/api/v1/admin/queue/", "/api/v1/admin/queue/a/b",
		"/api/v1/admin/tokens/invalid.id", "/api/v1/admin/token-registrations/x%2fy",
	}
	for _, role := range []Role{RoleViewer, RoleOperator} {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			for _, path := range allowed {
				if !RoleAllowsRequest(role, method, path) {
					t.Errorf("%s %s %s denied", role, method, path)
				}
			}
			for _, path := range denied {
				if RoleAllowsRequest(role, method, path) {
					t.Errorf("%s %s %s unexpectedly allowed", role, method, path)
				}
			}
		}
	}
}

func TestRole5130MiddlewareFutureReadFailClosed(t *testing.T) {
	for _, role := range []Role{RoleViewer, RoleOperator} {
		calls := 0
		h := RoleAuthMiddleware(map[Role]string{role: "credential"}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusNoContent) }))
		for _, tc := range []struct {
			path string
			want int
		}{
			{"/api/v1/admin/dashboard", http.StatusNoContent},
			{"/api/v1/admin/secret-future", http.StatusForbidden},
			{"/api/v1/admin/tokens/abc/private-key", http.StatusForbidden},
			{"/api/v1/admin/claim/abc/retry", http.StatusForbidden},
			{"/api/v1/admin/claim/abc", http.StatusNoContent},
		} {
			r := httptest.NewRequest(http.MethodGet, tc.path, nil)
			r.Header.Set("Authorization", "Bearer credential")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Errorf("%s %s: %d != %d", role, tc.path, w.Code, tc.want)
			}
		}
		if calls != 2 {
			t.Errorf("%s downstream calls=%d want 2", role, calls)
		}
	}
}
