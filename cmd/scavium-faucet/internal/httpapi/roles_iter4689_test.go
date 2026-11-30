package httpapi

import (
	"net/http/httptest"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"testing"
)

func TestAdmin4689RoleRouting(t *testing.T) {
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{admin.RoleAdmin: "a", admin.RoleOperator: "o", admin.RoleViewer: "v"}})
	cases := []struct {
		token, method, path string
		status              int
	}{
		{"v", "POST", "/api/v1/admin/faucet/mode", 403},
		{"o", "POST", "/api/v1/admin/faucet/mode", 403},
		{"o", "POST", "/api/v1/admin/tokens/x/disable", 403},
		{"v", "GET", "/api/v1/admin/tokens", 200},
		{"a", "GET", "/api/v1/admin/tokens", 200},
		{"invalid", "GET", "/api/v1/admin/tokens", 401},
	}
	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.path, nil)
		r.Header.Set("Authorization", "Bearer "+c.token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.status {
			t.Errorf("%s %s %s: %d != %d", c.token, c.method, c.path, w.Code, c.status)
		}
	}
}
