package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/iputil"
)

// The identity recorded for admin traffic must be the client actually
// observed by the configured trusted proxy, not a spoofed XFF prefix. Both
// authorization and the IP attribution are exercised against the production
// handler rather than independently mocked permission functions.
func TestAdmin5417TrustedProxyAppendedXFF(t *testing.T) {
	h := NewHandler(Dependencies{TrustedProxy: "127.0.0.1", AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "admin5417", admin.RoleViewer: "viewer5417", admin.RoleOperator: "operator5417",
	}})
	for _, tc := range []struct {
		name, remote, xff, real, token, path, method, actor string
		status                                              int
	}{
		{"viewer-spoofed-prefix", "127.0.0.1:8080", "192.0.2.1, 198.51.100.27", "192.0.2.1", "viewer5417", "/api/v1/admin/tokens", http.MethodGet, "198.51.100.27", http.StatusOK},
		{"admin-spoofed-prefix", "127.0.0.1:8080", "192.0.2.1, 198.51.100.27", "192.0.2.1", "admin5417", "/api/v1/admin/tokens", http.MethodGet, "198.51.100.27", http.StatusOK},
		{"viewer-write-prohibited", "127.0.0.1:8080", "192.0.2.1, 198.51.100.27", "192.0.2.1", "viewer5417", "/api/v1/admin/tokens/example/disable", http.MethodPost, "198.51.100.27", http.StatusForbidden},
		{"invalid-chain-fails-closed", "127.0.0.1:8080", "192.0.2.1,invalid", "192.0.2.1", "admin5417", "/api/v1/admin/tokens", http.MethodGet, "127.0.0.1", http.StatusOK},
		{"untrusted-peer", "203.0.113.18:8080", "192.0.2.1,198.51.100.27", "192.0.2.1", "admin5417", "/api/v1/admin/tokens", http.MethodGet, "203.0.113.18", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, nil)
			r.RemoteAddr = tc.remote
			r.Header.Set("X-Forwarded-For", tc.xff)
			r.Header.Set("X-Real-IP", tc.real)
			r.Header.Set("Authorization", "Bearer "+tc.token)
			if got := iputil.RealIP(r, "127.0.0.1"); got != tc.actor {
				t.Fatalf("actor=%q want %q", got, tc.actor)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("HTTP %d want %d: %s", w.Code, tc.status, w.Body.String())
			}
		})
	}
}
