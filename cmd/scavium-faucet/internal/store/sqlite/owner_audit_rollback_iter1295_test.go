package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A failed audit insertion must roll back the owner-authorized campaign write.
func TestOwnerCampaign1295AuditFailureRollsBackCreateUpdateDisable(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001295")
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES ('t1295','T1295','Test','erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, owner.Hex(), formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "c1295", Name: "original", TokenID: "t1295", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_owner_audit1295 BEFORE INSERT ON admin_audit_logs WHEN NEW.target = 'c1295' BEGIN SELECT RAISE(ABORT, 'forced audit failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "actor"); err == nil {
		t.Fatal("create succeeded without audit")
	}
	if _, err = s.GetCampaign(ctx, c.ID); err == nil {
		t.Fatal("create survived audit failure")
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_owner_audit1295`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "actor"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_owner_audit1295 BEFORE INSERT ON admin_audit_logs WHEN NEW.target = 'c1295' BEGIN SELECT RAISE(ABORT, 'forced audit failure'); END`); err != nil {
		t.Fatal(err)
	}
	c.Name = "unaudited-update"
	if _, err = s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "actor"); err == nil {
		t.Fatal("update succeeded without audit")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "original" {
		t.Fatalf("update persisted without audit: %q", got.Name)
	}
	if err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "actor"); err == nil {
		t.Fatal("disable succeeded without audit")
	}
	got, err = s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled {
		t.Fatal("disable persisted without audit")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target = ?`, c.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("unexpected audit count: %d", count)
	}
}
