package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestRole4699OperatorRoutingUnsafeIDs(t *testing.T) {
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{admin.RoleAdmin: "admin", admin.RoleOperator: "operator", admin.RoleViewer: "viewer"}})
	for _, path := range []string{"/api/v1/admin/claim/a.b/retry", "/api/v1/admin/claim/a%2Fb/retry", "/api/v1/admin/claim/a%5Cb/cancel", "/api/v1/admin/claim/../retry"} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("Authorization", "Bearer operator")
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden && rr.Code != http.StatusNotFound && rr.Code != http.StatusMovedPermanently {
			t.Errorf("path %q status %d", path, rr.Code)
		}
	}
}
