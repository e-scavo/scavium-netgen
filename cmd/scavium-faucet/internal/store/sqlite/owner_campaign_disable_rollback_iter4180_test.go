package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4180DisableLedgerFailureRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4180", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4180", Name: "original", TokenID: "token4180", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_disable_ledger_4180 BEFORE INSERT ON owner_campaign_request_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "disable4180"); err == nil {
		t.Fatal("expected ledger failure")
	}
	var enabled int
	var version string
	if err = s.db.QueryRowContext(ctx, `SELECT enabled,updated_at FROM campaigns WHERE id=?`, c.ID).Scan(&enabled, &version); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 || version != formatTime(created.UpdatedAt) {
		t.Fatalf("disable escaped rollback enabled=%d version=%s", enabled, version)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable'`, c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit escaped rollback %d %v", count, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key='disable4180'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("ledger escaped rollback %d %v", count, err)
	}
	_, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_disable_ledger_4180`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "disable4180"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "disable4180"); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable'`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("duplicate disable audit %d %v", count, err)
	}
}
