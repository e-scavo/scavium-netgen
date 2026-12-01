package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/iputil"
)

// Iter5298: end-to-end HTTP admin role decisions must not depend on spoofed
// forwarding headers, including when a trusted direct peer uses IPv6.
func TestAdmin5298RolesAndProxyTrustBoundary(t *testing.T) {
	h := NewHandler(Dependencies{AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "admin5298", admin.RoleOperator: "operator5298", admin.RoleViewer: "viewer5298",
	}, TrustedProxy: "::1"})
	for _, tc := range []struct {
		name, remote, token, method, path, forwarded, actor string
		want                                                int
	}{
		{"admin_trusted_ipv6", "[::1]:4000", "admin5298", http.MethodGet, "/api/v1/admin/tokens", "198.51.100.11", "198.51.100.11", http.StatusOK},
		{"viewer_trusted_ipv6_read", "[::1]:4000", "viewer5298", http.MethodGet, "/api/v1/admin/tokens", "198.51.100.12", "198.51.100.12", http.StatusOK},
		{"viewer_cannot_mutate", "[::1]:4000", "viewer5298", http.MethodPost, "/api/v1/admin/tokens/x/disable", "198.51.100.12", "198.51.100.12", http.StatusForbidden},
		{"operator_cannot_mutate_catalog", "[::1]:4000", "operator5298", http.MethodPost, "/api/v1/admin/tokens/x/disable", "198.51.100.13", "198.51.100.13", http.StatusForbidden},
		{"admin_untrusted_ipv6", "[2001:db8::1]:4000", "admin5298", http.MethodGet, "/api/v1/admin/tokens", "198.51.100.14", "2001:db8::1", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.RemoteAddr = tc.remote
			req.Header.Set("Authorization", "Bearer "+tc.token)
			req.Header.Set("X-Forwarded-For", tc.forwarded)
			if got := iputil.RealIP(req, "::1"); got != tc.actor {
				t.Fatalf("actor %q want %q", got, tc.actor)
			}
			out := httptest.NewRecorder()
			h.ServeHTTP(out, req)
			if out.Code != tc.want {
				t.Fatalf("HTTP %d want %d: %s", out.Code, tc.want, out.Body.String())
			}
		})
	}
}
