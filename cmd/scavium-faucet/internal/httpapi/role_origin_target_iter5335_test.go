package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// TestAdmin5335 exercises the actual HTTP router rather than only the
// permission predicate. Host headers are not absolute-form request targets.
func TestAdmin5335AbsoluteTargetRejectedAtRouter(t *testing.T) {
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "admin5335", admin.RoleViewer: "viewer5335",
	}, AdminService: admin.NewInMemoryAdminService()})
	for _, credential := range []string{"admin5335", "viewer5335"} {
		for _, tc := range []struct {
			name   string
			change func(*http.Request)
		}{
			{"absolute-url", func(r *http.Request) { r.URL.Scheme = "https"; r.URL.Host = "some.example" }},
			{"host-on-url", func(r *http.Request) { r.URL.Host = "some.example" }},
			{"fragment", func(r *http.Request) { r.URL.Fragment = "outside" }},
		} {
			t.Run(credential+"/"+tc.name, func(t *testing.T) {
				r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard", nil)
				r.Header.Set("Authorization", "Bearer "+credential)
				tc.change(r)
				w := httptest.NewRecorder()
				h.ServeHTTP(w, r)
				if w.Code != http.StatusForbidden {
					t.Fatalf("unexpected response %d: %s", w.Code, w.Body.String())
				}
			})
		}
		t.Run(credential+"/origin-form", func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard?limit=1", nil)
			r.Header.Set("Authorization", "Bearer "+credential)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code == http.StatusForbidden {
				t.Fatalf("origin-form rejected: %s", w.Body.String())
			}
		})
	}
}
