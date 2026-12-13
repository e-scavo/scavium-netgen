package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestBlocklist4230RouterAuthorizationBeforeDurableMutation(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "auth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	deps := testAdminDeps()
	deps.AdminService = admin.NewSQLiteReadAdminService(s)
	h := NewHandler(deps)
	for _, tc := range []struct {
		name, method, auth, key string
		want                    int
	}{
		{"anonymous-add", http.MethodPost, "", "auth4230-add", http.StatusUnauthorized},
		{"wrong-add", http.MethodPost, "Bearer wrong", "auth4230-add", http.StatusUnauthorized},
		{"anonymous-remove", http.MethodDelete, "", "auth4230-remove", http.StatusUnauthorized},
		{"wrong-remove", http.MethodDelete, "Bearer wrong", "auth4230-remove", http.StatusUnauthorized},
		{"authorized-add", http.MethodPost, "Bearer " + testAdminToken, "auth4230-add", http.StatusCreated},
		{"authorized-remove", http.MethodDelete, "Bearer " + testAdminToken, "auth4230-remove", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uri := "/api/v1/admin/blocklist"
			if tc.method == http.MethodDelete {
				uri += "?key_type=ip&value=203.0.113.230"
			}
			req := httptest.NewRequest(tc.method, uri, strings.NewReader(`{"key_type":"ip","value":"203.0.113.230","reason":"authorized"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", tc.key)
			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
	blocked, _, err := s.IsBlocked(context.Background(), abuse.KeyTypeIP, "203.0.113.230")
	if err != nil || blocked {
		t.Fatalf("final blocklist state=%v err=%v", blocked, err)
	}
}
