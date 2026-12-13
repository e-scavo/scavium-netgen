package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdmin4433StaleDisableReceiptReturnsConflict(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "disable-stale.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC()
	c, err := db.CreateCampaign(ctx, domain.Campaign{ID: "campaign-4433", Name: "Campaign", Enabled: true, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	deps := testAdminDeps()
	deps.AdminService = admin.NewSQLiteReadAdminService(db)
	h := NewHandler(deps)
	send := func(want int, wantCode string) {
		t.Helper()
		req := adminRequest(http.MethodPost, "/api/v1/admin/campaigns/"+c.ID+"/disable", nil)
		req.Header.Set("Idempotency-Key", "disable-4433")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want || (wantCode != "" && !strings.Contains(rec.Body.String(), wantCode)) {
			t.Fatalf("status=%d body=%s want=%d code=%s", rec.Code, rec.Body.String(), want, wantCode)
		}
	}
	send(http.StatusOK, "")
	send(http.StatusOK, "")
	// The verified activation path is separately tested; simulate its persisted outcome.
	c.Enabled = true
	if _, err := db.UpdateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	send(http.StatusConflict, "campaign_disable_superseded")
	got, err := db.GetCampaign(ctx, c.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("stale replay disabled campaign: %+v %v", got, err)
	}
	logs, err := db.ListAdminAudit(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, l := range logs {
		if l.Action == "campaign_disable" && l.Target == c.ID {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("disable audits=%d want 1", count)
	}
}
