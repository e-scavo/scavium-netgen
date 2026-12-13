package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestAllowlist4232RejectsUnsupportedIdempotencyWithoutWrites(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "allowlist4232.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	deps := testAdminDeps()
	deps.AdminService = admin.NewSQLiteReadAdminService(s)
	h := NewHandler(deps)
	for _, tc := range []struct {
		name, auth string
		keys       []string
		want       int
	}{
		{"unauthorized", "", []string{"key4232"}, http.StatusUnauthorized},
		{"valid-key", "Bearer " + testAdminToken, []string{"key4232"}, http.StatusBadRequest},
		{"empty-key", "Bearer " + testAdminToken, []string{""}, http.StatusBadRequest},
		{"spaces-key", "Bearer " + testAdminToken, []string{"   "}, http.StatusBadRequest},
		{"long-key", "Bearer " + testAdminToken, []string{strings.Repeat("a", 129)}, http.StatusBadRequest},
		{"duplicate-key", "Bearer " + testAdminToken, []string{"first", "second"}, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/allowlist", strings.NewReader(`{"campaign_id":"missing","address":"0x1111111111111111111111111111111111111111"}`))
			req.Header.Set("Content-Type", "application/json")
			if tc.auth != "" {
				req.Header.Set("Authorization", tc.auth)
			}
			for _, k := range tc.keys {
				req.Header.Add("Idempotency-Key", k)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}
