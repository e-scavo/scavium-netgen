package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/iputil"
)

// The full administrative route must not authorize one of two differently
// cased Authorization fields supplied by an alternate HTTP adapter. Nor may
// it attribute the client IP to either of two differently cased XFF fields.
func TestAdmin5432CaseVariantHeadersThroughRouter(t *testing.T) {
	h := NewHandler(Dependencies{TrustedProxy: "127.0.0.1", AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "admin5432", admin.RoleViewer: "viewer5432",
	}})
	for _, tc := range []struct {
		name       string
		headers    http.Header
		wantStatus int
		wantIP     string
	}{
		{"legitimate", http.Header{"Authorization": {"Bearer admin5432"}, "X-Forwarded-For": {"198.51.100.11"}}, http.StatusOK, "198.51.100.11"},
		{"alternate-case-legitimate", http.Header{"authorization": {"Bearer viewer5432"}, "x-forwarded-for": {"198.51.100.12"}}, http.StatusOK, "198.51.100.12"},
		{"duplicate-authorization-identical", http.Header{"Authorization": {"Bearer admin5432"}, "authorization": {"Bearer admin5432"}}, http.StatusUnauthorized, "127.0.0.1"},
		{"duplicate-authorization-conflicting", http.Header{"Authorization": {"Bearer admin5432"}, "AUTHORIZATION": {"Bearer viewer5432"}}, http.StatusUnauthorized, "127.0.0.1"},
		{"duplicate-XFF", http.Header{"Authorization": {"Bearer admin5432"}, "X-Forwarded-For": {"198.51.100.11"}, "x-forwarded-for": {"198.51.100.12"}}, http.StatusOK, "127.0.0.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tokens", nil)
			r.RemoteAddr = "127.0.0.1:38080"
			r.Header = tc.headers
			if got := iputil.RealIP(r, "127.0.0.1"); got != tc.wantIP {
				t.Fatalf("identity %q want %q", got, tc.wantIP)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.wantStatus {
				t.Fatalf("status %d want %d; body %s", w.Code, tc.wantStatus, w.Body.String())
			}
		})
	}
}
