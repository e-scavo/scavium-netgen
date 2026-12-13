package httpapi

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAllowlist4235HTTPDurableReplayConflict(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "allowlist4235.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	deps := testAdminDeps()
	deps.AdminService = admin.NewSQLiteReadAdminService(s)
	h := NewHandler(deps)
	// The campaign must exist before a keyed allowlist write can be accepted.
	// Campaign creation is performed through the authenticated admin endpoint.
	_ = domain.CampaignScopeAllowlist
	create := httptest.NewRequest(http.MethodPost, "/api/v1/admin/campaigns", strings.NewReader(`{"id":"allow4235","name":"Allow 4235","scope":"allowlist","enabled":true}`))
	create.Header.Set("Content-Type", "application/json")
	create.Header.Set("Authorization", "Bearer "+testAdminToken)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, create)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create campaign status=%d body=%s", rec.Code, rec.Body.String())
	}
	for _, tc := range []struct {
		name, key, note string
		want            int
	}{
		{"create", "key4235", "first", http.StatusCreated},
		{"replay", "key4235", "first", http.StatusCreated},
		{"payload-conflict", "key4235", "different", http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := `{"campaign_id":"allow4235","address":"0x0000000000000000000000000000000000004235","note":"` + tc.note + `"}`
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/allowlist", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+testAdminToken)
			req.Header.Set("Idempotency-Key", tc.key)
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", res.Code, tc.want, res.Body.String())
			}
		})
	}
}
