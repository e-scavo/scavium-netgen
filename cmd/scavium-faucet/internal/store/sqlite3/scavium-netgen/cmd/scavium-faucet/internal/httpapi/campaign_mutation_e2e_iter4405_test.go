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
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// A real HTTP request must traverse the admin adapter and durable SQLite ledger.
// Closing SQLite and rebuilding the handler must not consume another receipt.
func TestAdmin4405CampaignMutationHTTPRestartSQLite(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "campaign-mutations.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for _, id := range []string{"campaign-4405-a", "campaign-4405-b"} {
		if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Before", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	makeHandler := func() http.Handler {
		deps := testAdminDeps()
		deps.AdminService = admin.NewSQLiteReadAdminService(db)
		return NewHandler(deps)
	}
	handler := makeHandler()
	call := func(method, path, key string, body any, want int) {
		t.Helper()
		req := adminRequest(method, path, body)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s key=%s got %d want %d: %s", method, path, key, rec.Code, want, rec.Body.String())
		}
	}
	update := "/api/v1/admin/campaigns/campaign-4405-a"
	body := admin.CampaignRequest{ID: "campaign-4405-a", Name: "After", Scope: "public", Enabled: true}
	call(http.MethodPut, update, "update-4405", body, http.StatusOK)
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	handler = makeHandler()
	call(http.MethodPut, update, "update-4405", body, http.StatusOK)
	different := body
	different.Name = "Different"
	call(http.MethodPut, update, "update-4405", different, http.StatusConflict)
	different = body
	different.ID = "campaign-4405-b"
	call(http.MethodPut, "/api/v1/admin/campaigns/campaign-4405-b", "update-4405", different, http.StatusConflict)
	disable := "/api/v1/admin/campaigns/campaign-4405-a/disable"
	call(http.MethodPost, disable, "disable-4405", nil, http.StatusOK)
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	handler = makeHandler()
	call(http.MethodPost, disable, "disable-4405", nil, http.StatusOK)
	call(http.MethodPost, "/api/v1/admin/campaigns/campaign-4405-b/disable", "disable-4405", nil, http.StatusConflict)
	logs, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, e := range logs {
		if e.Target == "campaign-4405-a" {
			counts[e.Action]++
		}
	}
	if counts["campaign_update"] != 1 || counts["campaign_disable"] != 1 {
		t.Fatalf("duplicate or missing audits: %+v", counts)
	}
}

// A retry after a confirmed disable cannot silently re-enable a campaign
// through the older update receipt. The two operation ledgers are distinct,
// but the persisted policy must still be checked before update replay.
func TestAdmin4406UpdateReceiptCannotUndoDisable(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "ordered.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	if _, err = db.CreateCampaign(ctx, domain.Campaign{ID: "ordered-4406", Name: "Before", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	deps := testAdminDeps()
	deps.AdminService = admin.NewSQLiteReadAdminService(db)
	handler := NewHandler(deps)
	send := func(method, path, key string, body any, want int) {
		t.Helper()
		req := adminRequest(method, path, body)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s: %d want %d %s", path, rec.Code, want, rec.Body.String())
		}
	}
	update := "/api/v1/admin/campaigns/ordered-4406"
	body := admin.CampaignRequest{ID: "ordered-4406", Name: "After", Scope: "public", Enabled: true}
	send(http.MethodPut, update, "ordered-update-4406", body, http.StatusOK)
	send(http.MethodPost, update+"/disable", "ordered-disable-4406", nil, http.StatusOK)
	send(http.MethodPut, update, "ordered-update-4406", body, http.StatusConflict)
	campaign, err := db.GetCampaign(ctx, "ordered-4406")
	if err != nil {
		t.Fatal(err)
	}
	if campaign.Enabled {
		t.Fatal("stale update replay re-enabled disabled campaign")
	}
}
