package admin

import (
	"net/http"
	"testing"
)

func TestAdmin5314MutationOnlyDetailsCannotBeReadByLowerRoles(t *testing.T) {
	for _, role := range []Role{RoleViewer, RoleOperator} {
		for _, path := range []string{
			"/api/v1/admin/tokens/valid_01",
			"/api/v1/admin/token-registrations/valid_01",
			"/api/v1/admin/campaigns/valid_01",
		} {
			for _, method := range []string{http.MethodGet, http.MethodHead} {
				if RoleAllowsRequest(role, method, path) {
					t.Errorf("%s %s got permission on mutation-only %s", role, method, path)
				}
			}
		}
		for _, path := range []string{
			"/api/v1/admin/tokens", "/api/v1/admin/token-registrations", "/api/v1/admin/campaigns", "/api/v1/admin/claim/valid_01",
		} {
			if !RoleAllowsRequest(role, http.MethodGet, path) {
				t.Errorf("%s lost real read resource %s", role, path)
			}
		}
	}
	// Admin continues to reach handlers and receive their original 405 for
	// unsupported methods, preserving the documented router contract.
	for _, path := range []string{
		"/api/v1/admin/tokens/valid_01", "/api/v1/admin/token-registrations/valid_01/review", "/api/v1/admin/campaigns/valid_01",
	} {
		if !RoleAllowsRequest(RoleAdmin, http.MethodGet, path) {
			t.Errorf("admin legacy method contract lost for %s", path)
		}
	}
}
