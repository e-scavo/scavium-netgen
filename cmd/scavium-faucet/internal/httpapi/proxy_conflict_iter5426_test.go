package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/iputil"
)

// Exercise the real administrative router while rejecting mismatched
// forwarding header interpretations. Authorization remains role-based;
// identity must never be taken from X-Real-IP after a malformed XFF.
func TestAdmin5426ConflictingForwardingHeaders(t *testing.T) {
	h := NewHandler(Dependencies{TrustedProxy: "127.0.0.1", AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "admin5426", admin.RoleViewer: "viewer5426",
	}})
	for _, tc := range []struct {
		name, xff, real, token, method, path, wantIP string
		wantStatus                                   int
	}{
		{"invalid-single-admin", "spoofed", "198.51.100.55", "admin5426", http.MethodGet, "/api/v1/admin/tokens", "127.0.0.1", http.StatusOK},
		{"invalid-chain-viewer", "203.0.113.1,invalid", "198.51.100.55", "viewer5426", http.MethodGet, "/api/v1/admin/tokens", "127.0.0.1", http.StatusOK},
		{"valid-chain-viewer", "203.0.113.1,198.51.100.31", "203.0.113.1", "viewer5426", http.MethodGet, "/api/v1/admin/tokens", "198.51.100.31", http.StatusOK},
		{"invalid-chain-viewer-write", "203.0.113.1,invalid", "198.51.100.55", "viewer5426", http.MethodPost, "/api/v1/admin/tokens/test/disable", "127.0.0.1", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, tc.path, nil)
			r.RemoteAddr = "127.0.0.1:8080"
			r.Header.Set("X-Forwarded-For", tc.xff)
			r.Header.Set("X-Real-IP", tc.real)
			r.Header.Set("Authorization", "Bearer "+tc.token)
			if got := iputil.RealIP(r, "127.0.0.1"); got != tc.wantIP {
				t.Fatalf("real IP %q want %q", got, tc.wantIP)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.wantStatus {
				t.Fatalf("status %d want %d: %s", w.Code, tc.wantStatus, w.Body.String())
			}
		})
	}
}
