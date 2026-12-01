package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// Admin-only role credential configurations are valid without a legacy
// AdminToken or any viewer/operator credentials. The ordinary bearer guard
// must still reject unauthorized requests and privileged methods.
func TestAdmin5285AdminOnlyRoleCredential(t *testing.T) {
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{admin.RoleAdmin: "admin5285"}})
	for _, tc := range []struct {
		name, token, method, path string
		want                      int
	}{
		{"configured_admin_read", "admin5285", http.MethodGet, "/api/v1/admin/tokens", http.StatusOK},
		{"configured_admin_write", "admin5285", http.MethodPost, "/api/v1/admin/tokens/x/disable", http.StatusNotFound},
		{"wrong_token", "other", http.MethodGet, "/api/v1/admin/tokens", http.StatusUnauthorized},
		{"no_token", "", http.MethodGet, "/api/v1/admin/tokens", http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, nil)
			if tc.token != "" {
				r.Header.Set("Authorization", "Bearer "+tc.token)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("got %d %q, want %d", w.Code, w.Body.String(), tc.want)
			}
		})
	}
}

// A legacy admin credential continues to take precedence when both admin
// credential sources are supplied. An operator token remains nonprivileged.
func TestAdmin5286LegacyOverrideAndRoleIsolation(t *testing.T) {
	h := NewHandler(Dependencies{
		AdminToken:      "legacy5286",
		AdminRoleTokens: map[admin.Role]string{admin.RoleAdmin: "other-admin5286", admin.RoleOperator: "operator5286"},
	})
	for _, tc := range []struct {
		token, method, path string
		want                int
	}{
		{"legacy5286", http.MethodGet, "/api/v1/admin/tokens", http.StatusOK},
		{"other-admin5286", http.MethodGet, "/api/v1/admin/tokens", http.StatusUnauthorized},
		{"operator5286", http.MethodPost, "/api/v1/admin/tokens/x/disable", http.StatusForbidden},
		{"operator5286", http.MethodGet, "/api/v1/admin/tokens", http.StatusOK},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.Header.Set("Authorization", "Bearer "+tc.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("token %s: %d %s, expected %d", tc.token, w.Code, strings.TrimSpace(w.Body.String()), tc.want)
		}
	}
}
