package httpapi

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/iputil"
)

// A real nginx single-hop proxy exercises the actual TCP peer and its
// proxy_add_x_forwarded_for semantics. This is a local acceptance regression,
// NOT validation of an operator's deployed nginx topology or firewall.
func TestPX51Nginx5533RealSingleHopAndAdminRoles(t *testing.T) {
	nginx, err := exec.LookPath("nginx")
	if err != nil {
		t.Skip("nginx unavailable; deployed topology remains unverified")
	}

	h := NewHandler(Dependencies{TrustedProxy: "127.0.0.1", AdminRoleTokens: map[admin.Role]string{
		admin.RoleAdmin: "px51-admin-5533", admin.RoleViewer: "px51-viewer-5533", admin.RoleOperator: "px51-operator-5533",
	}})
	app := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Acceptance-Client", iputil.RealIP(r, "127.0.0.1"))
		h.ServeHTTP(w, r)
	}))
	defer app.Close()
	host, portString, err := net.SplitHostPort(strings.TrimPrefix(app.URL, "http://"))
	if err != nil || host != "127.0.0.1" {
		t.Fatalf("unexpected app endpoint: %s (%v)", app.URL, err)
	}
	appPort, err := strconv.Atoi(portString)
	if err != nil {
		t.Fatal(err)
	}
	reservation, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	nginxPort := reservation.Addr().(*net.TCPAddr).Port
	reservation.Close()

	dir := t.TempDir()
	cfg := filepath.Join(dir, "nginx.conf")
	// Host, port and paths are produced by the test and never accept input
	// from an HTTP requester. No root privileges or global nginx config needed.
	content := fmt.Sprintf(`worker_processes 1;
error_log %s/error.log info;
pid %s/nginx.pid;
events { worker_connections 64; }
http {
 access_log off;
 server {
  listen 127.0.0.1:%d;
  location / {
   proxy_pass http://127.0.0.1:%d;
   proxy_set_header Host $host;
   proxy_set_header X-Real-IP $remote_addr;
   proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
  }
 }
}
`, dir, dir, nginxPort, appPort)
	if err := os.WriteFile(cfg, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, nginx, "-c", cfg, "-g", "daemon off;")
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("nginx start: %v", err)
	}
	defer func() { cancel(); _ = cmd.Wait() }()

	client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	defer client.CloseIdleConnections()
	url := fmt.Sprintf("http://127.0.0.1:%d/api/v1/admin/tokens", nginxPort)
	for i := 0; i < 100; i++ {
		req, _ := http.NewRequest(http.MethodGet, url, nil)
		req.Header.Set("Authorization", "Bearer px51-viewer-5533")
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			break
		}
		if i == 99 {
			t.Fatalf("nginx did not become ready: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	for _, tc := range []struct {
		name, token, method, path, xff, wantClient string
		wantStatus                                 int
	}{
		{"viewer_spoofed_chain", "px51-viewer-5533", http.MethodGet, "/api/v1/admin/tokens", "203.0.113.45", "127.0.0.1", http.StatusOK},
		{"admin_spoofed_chain", "px51-admin-5533", http.MethodGet, "/api/v1/admin/tokens", "198.51.100.10, 203.0.113.45", "127.0.0.1", http.StatusOK},
		{"viewer_cannot_disable", "px51-viewer-5533", http.MethodPost, "/api/v1/admin/tokens/t/disable", "198.51.100.10", "127.0.0.1", http.StatusForbidden},
		{"operator_cannot_disable", "px51-operator-5533", http.MethodPost, "/api/v1/admin/tokens/t/disable", "198.51.100.10", "127.0.0.1", http.StatusForbidden},
		{"missing_auth_still_unauthorized", "", http.MethodGet, "/api/v1/admin/tokens", "198.51.100.10", "127.0.0.1", http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(tc.method, fmt.Sprintf("http://127.0.0.1:%d%s", nginxPort, tc.path), nil)
			if err != nil {
				t.Fatal(err)
			}
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			req.Header.Set("X-Forwarded-For", tc.xff)
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("HTTP %d, want %d", resp.StatusCode, tc.wantStatus)
			}
			if got := resp.Header.Get("X-Acceptance-Client"); got != tc.wantClient {
				t.Fatalf("identity %q, want %q", got, tc.wantClient)
			}
		})
	}
}
