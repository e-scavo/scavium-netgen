package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// The middleware must not expose POST-only queue controls to read-only
// credentials. An administrator still reaches the router, which returns 405
// on a GET and preserves the documented Allow: POST contract.
func TestAdmin5311QueueControlRoleBoundaryHTTP(t *testing.T) {
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "admin5311", admin.RoleViewer: "viewer5311", admin.RoleOperator: "operator5311",
	}, AdminService: admin.NewInMemoryAdminService()})
	for _, path := range []string{"/api/v1/admin/queue/retry", "/api/v1/admin/queue/cancel"} {
		for _, tc := range []struct {
			bearer string
			want   int
			allow  string
		}{
			{"viewer5311", http.StatusForbidden, ""},
			{"operator5311", http.StatusForbidden, ""},
			{"admin5311", http.StatusMethodNotAllowed, http.MethodPost},
		} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Authorization", "Bearer "+tc.bearer)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want || (tc.allow != "" && rec.Header().Get("Allow") != tc.allow) {
				t.Errorf("%s %s: got %d allow=%q, want %d allow=%q", tc.bearer, path, rec.Code, rec.Header().Get("Allow"), tc.want, tc.allow)
			}
		}
		// Iter5312: operator POST to the legacy queue endpoint must remain
		// forbidden (only claim/{id} actions are operator-authorized), while
		// an admin POST is passed to the handler for normal input validation.
		for _, tc := range []struct {
			bearer string
			want   int
		}{
			{"operator5311", http.StatusForbidden},
			{"viewer5311", http.StatusForbidden},
			{"admin5311", http.StatusBadRequest},
		} {
			req := httptest.NewRequest(http.MethodPost, path, nil)
			req.Header.Set("Authorization", "Bearer "+tc.bearer)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("POST %s %s: got %d want %d: %s", tc.bearer, path, rec.Code, tc.want, rec.Body.String())
			}
		}
	}
}
