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

// A confirmed later update supersedes an earlier receipt. The earlier request
// must return a terminal conflict rather than suggesting an uncertain commit.
func TestAdmin4428SupersededUpdateHTTP(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "updates.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	id := "campaign-4428"
	if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Before", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	deps := testAdminDeps()
	deps.AdminService = admin.NewSQLiteReadAdminService(db)
	h := NewHandler(deps)
	send := func(key, name string, want int) {
		t.Helper()
		req := adminRequest(http.MethodPut, "/api/v1/admin/campaigns/"+id, admin.CampaignRequest{ID: id, Name: name, Scope: "public", Enabled: false})
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("key=%s status=%d want=%d body=%s", key, rec.Code, want, rec.Body.String())
		}
	}
	send("first-4428", "First", http.StatusOK)
	send("first-4428", "First", http.StatusOK)
	send("second-4428", "Second", http.StatusOK)
	send("first-4428", "First", http.StatusConflict)
	send("second-4428", "Second", http.StatusOK)
	c, err := db.GetCampaign(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if c.Name != "Second" {
		t.Fatalf("stale replay changed name to %q", c.Name)
	}
	logs, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, l := range logs {
		if l.Target == id && l.Action == "campaign_update" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("expected two successful updates, got %d audit records", count)
	}
}
