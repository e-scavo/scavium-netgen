package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// A real local router is exercised; no database, RPC, claims or writes are used.
func TestAdmin6519WhoAmIRolesReadOnly(t *testing.T) {
	tokens := map[admin.Role]string{
		admin.RoleAdmin: "secret-admin-6519", admin.RoleOperator: "secret-operator-6519", admin.RoleViewer: "secret-viewer-6519",
	}
	handler := NewHandler(Dependencies{AdminRoleTokens: tokens})
	cases := []struct {
		name, token, wantRole string
		status                int
	}{
		{"anonymous", "", "", http.StatusUnauthorized},
		{"invalid", "wrong-token-6519", "", http.StatusUnauthorized},
		{"admin", tokens[admin.RoleAdmin], "admin", http.StatusOK},
		{"operator", tokens[admin.RoleOperator], "operator", http.StatusOK},
		{"viewer", tokens[admin.RoleViewer], "viewer", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/whoami", nil)
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("got HTTP %d want %d", rec.Code, tc.status)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" && rec.Code == http.StatusOK {
				t.Fatalf("role response caching not disabled: %q", got)
			}
			body := rec.Body.String()
			for _, secret := range tokens {
				if strings.Contains(body, secret) {
					t.Fatal("credential leaked into response")
				}
			}
			if rec.Code == http.StatusOK {
				var result map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}
				if len(result) != 1 || result["role"] != tc.wantRole {
					t.Fatalf("unexpected response %v", result)
				}
			}
		})
	}
}

func TestAdmin6519WhoAmIFailClosedAndLegacy(t *testing.T) {
	t.Run("legacy admin only", func(t *testing.T) {
		h := NewHandler(Dependencies{AdminToken: "legacy-admin-6519"})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/whoami", nil)
		req.Header.Set("Authorization", "Bearer legacy-admin-6519")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"role":"admin"`) {
			t.Fatalf("legacy admin: HTTP %d, body %s", rec.Code, rec.Body)
		}
	})
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{admin.RoleAdmin: "admin-6519", admin.RoleViewer: "viewer-6519"}})
	for _, tt := range []struct {
		method, token string
		status        int
	}{
		{http.MethodPost, "viewer-6519", http.StatusForbidden},
		{http.MethodPost, "admin-6519", http.StatusMethodNotAllowed},
		{http.MethodGet, "operator-absent", http.StatusUnauthorized},
		{http.MethodGet, "viewer-6519", http.StatusOK},
	} {
		req := httptest.NewRequest(tt.method, "/api/v1/admin/whoami", nil)
		req.Header.Set("Authorization", "Bearer "+tt.token)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tt.status {
			t.Errorf("%s: HTTP %d want %d", tt.method, rec.Code, tt.status)
		}
	}
	if admin.RoleAllowsRequest(admin.RoleViewer, http.MethodPost, "/api/v1/admin/whoami") ||
		admin.RoleAllowsRequest(admin.RoleOperator, http.MethodPost, "/api/v1/admin/whoami") {
		t.Fatal("role introspection acquired mutation permissions")
	}
}
