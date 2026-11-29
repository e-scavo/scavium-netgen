package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestOwnerCampaign4176UpdateLedgerFailureRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4176", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4176", Name: "original", TokenID: "token4176", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	version := formatTime(created.UpdatedAt)
	c.Name = "updated"
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_update_ledger_4176 BEFORE INSERT ON owner_campaign_request_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", version, "key4176"); err == nil {
		t.Fatal("expected ledger failure")
	}
	var name, storedVersion string
	if err = s.db.QueryRowContext(ctx, `SELECT name,updated_at FROM campaigns WHERE id=?`, c.ID).Scan(&name, &storedVersion); err != nil {
		t.Fatal(err)
	}
	if name != "original" || storedVersion != version {
		t.Fatalf("mutation escaped rollback: %s %s", name, storedVersion)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit escaped rollback %d %v", count, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key='key4176'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("ledger escaped rollback %d %v", count, err)
	}
	_, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_update_ledger_4176`)
	if err != nil {
		t.Fatal(err)
	}
	first, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", version, "key4176")
	if err != nil {
		t.Fatal(err)
	}
	replay, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", version, "key4176")
	if err != nil {
		t.Fatal(err)
	}
	if first.Name != "updated" || !first.UpdatedAt.Equal(replay.UpdatedAt) {
		t.Fatalf("replay mismatch: %#v %#v", first, replay)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audits %d %v", count, err)
	}
}
