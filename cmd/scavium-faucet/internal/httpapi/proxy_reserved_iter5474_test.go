package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/iputil"
)

func TestAdmin5474ReservedForwardedIdentityThroughRouter(t *testing.T) {
	h := NewHandler(Dependencies{TrustedProxy: "127.0.0.1", AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "admin5474", admin.RoleViewer: "viewer5474",
	}})
	for _, tc := range []struct {
		name, xff, token string
		want             int
		actor            string
	}{
		{"unspecified", "0.0.0.0", "viewer5474", http.StatusOK, "127.0.0.1"},
		{"multicast", "ff02::1", "viewer5474", http.StatusOK, "127.0.0.1"},
		{"broadcast", "255.255.255.255", "admin5474", http.StatusOK, "127.0.0.1"},
		{"valid", "198.51.100.27", "viewer5474", http.StatusOK, "198.51.100.27"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tokens", nil)
			r.RemoteAddr = "127.0.0.1:38080"
			r.Header.Set("Authorization", "Bearer "+tc.token)
			r.Header.Set("X-Forwarded-For", tc.xff)
			if got := iputil.RealIP(r, "127.0.0.1"); got != tc.actor {
				t.Fatalf("actor=%s expected %s", got, tc.actor)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d expected %d; %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}
