package admin

import (
	"net/http"
	"testing"
)

func TestRoles4695PermissionMatrix(t *testing.T) {
	reads := []string{"/api/v1/admin/claims", "/api/v1/admin/audit", "/api/v1/admin/campaigns", "/api/v1/admin/invitations", "/api/v1/admin/allowlist", "/api/v1/admin/blocklist", "/api/v1/admin/policy", "/api/v1/admin/faucet/mode", "/api/v1/admin/tokens", "/api/v1/admin/registrations", "/api/v1/admin/metrics"}
	for _, path := range reads {
		for _, role := range []Role{RoleViewer, RoleOperator, RoleAdmin} {
			if !RoleAllowsRequest(role, http.MethodGet, path) {
				t.Errorf("read denied: %s %s", role, path)
			}
		}
	}
	writes := []string{"/api/v1/admin/campaigns", "/api/v1/admin/campaigns/abc", "/api/v1/admin/invitations", "/api/v1/admin/allowlist", "/api/v1/admin/blocklist", "/api/v1/admin/policy", "/api/v1/admin/faucet/mode", "/api/v1/admin/tokens", "/api/v1/admin/registrations", "/api/v1/admin/audit", "/api/v1/admin/claim/id/approve"}
	for _, path := range writes {
		for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
			for _, role := range []Role{RoleViewer, RoleOperator} {
				if RoleAllowsRequest(role, method, path) {
					t.Errorf("unexpected privilege: %s %s %s", role, method, path)
				}
			}
		}
	}
	for _, action := range []string{"retry", "cancel"} {
		path := "/api/v1/admin/claim/id/" + action
		if !RoleAllowsRequest(RoleOperator, http.MethodPost, path) || RoleAllowsRequest(RoleViewer, http.MethodPost, path) {
			t.Errorf("invalid operational permission %s", path)
		}
	}
	for _, path := range []string{"/api/v1/admin/claim//retry", "/api/v1/admin/claim/id/retry/extra", "/api/v1/admin/claim/id/cancel/extra", "/api/v1/admin/claim/id/retry/", "/api/v1/admin/claim/id/retry%2fother", "/api/v1/admin/claim/../retry", "/api/v1/admin/claim/./cancel", "/api/v1/admin/claim/ /retry"} {
		if RoleAllowsRequest(RoleOperator, http.MethodPost, path) {
			t.Errorf("malformed operational path allowed: %s", path)
		}
	}
}
