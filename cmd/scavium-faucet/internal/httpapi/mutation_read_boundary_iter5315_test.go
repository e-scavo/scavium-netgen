package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestAdmin5315MutationOnlyDetailsHTTPRoleBoundary(t *testing.T) {
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "admin5315", admin.RoleViewer: "viewer5315", admin.RoleOperator: "operator5315",
	}, AdminService: admin.NewInMemoryAdminService()})
	paths := []struct{ path, allow string }{
		{"/api/v1/admin/tokens/one", http.MethodPut},
		{"/api/v1/admin/token-registrations/one/review", http.MethodPost},
		{"/api/v1/admin/campaigns/one", http.MethodPut},
	}
	for _, route := range paths {
		for _, tc := range []struct {
			token string
			want  int
		}{
			{"viewer5315", http.StatusForbidden},
			{"operator5315", http.StatusForbidden},
			{"admin5315", http.StatusMethodNotAllowed},
		} {
			req := httptest.NewRequest(http.MethodGet, route.path, nil)
			req.Header.Set("Authorization", "Bearer "+tc.token)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("GET %s %s: got %d want %d body=%s", tc.token, route.path, rec.Code, tc.want, rec.Body.String())
			}
			if tc.want == http.StatusMethodNotAllowed && rec.Header().Get("Allow") != route.allow {
				t.Errorf("GET %s wrong Allow=%q want %q", route.path, rec.Header().Get("Allow"), route.allow)
			}
		}
	}
}
