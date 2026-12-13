package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdmin4424KeyedDisableMissingVsAlreadyDisabled(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "status.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	_, err = db.CreateCampaign(ctx, domain.Campaign{ID: "campaign-4424", Name: "Campaign", Enabled: true, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	deps := testAdminDeps()
	deps.AdminService = admin.NewSQLiteReadAdminService(db)
	handler := NewHandler(deps)
	send := func(id, key string, want int) {
		t.Helper()
		req := adminRequest(http.MethodPost, "/api/v1/admin/campaigns/"+id+"/disable", nil)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("id=%s key=%s got=%d want=%d body=%s", id, key, rec.Code, want, rec.Body.String())
		}
	}
	send("missing-4424", "missing-key-4424", http.StatusNotFound)
	send("campaign-4424", "first-key-4424", http.StatusOK)
	send("campaign-4424", "first-key-4424", http.StatusOK)
	send("campaign-4424", "second-key-4424", http.StatusConflict)
	send("missing-4424", "missing-key-4424", http.StatusNotFound)
	// A missing target must not consume the key; after creation the same request succeeds.
	_, err = db.CreateCampaign(ctx, domain.Campaign{ID: "missing-4424", Name: "Created later", Enabled: true, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	send("missing-4424", "missing-key-4424", http.StatusOK)
	send("missing-4424", "missing-key-4424", http.StatusOK)
	logs, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, l := range logs {
		if l.Action == "campaign_disable" && l.Target == "campaign-4424" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected one disable audit, got %d", count)
	}
}
