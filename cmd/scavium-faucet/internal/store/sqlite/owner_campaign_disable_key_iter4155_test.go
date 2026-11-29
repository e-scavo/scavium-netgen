package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestOwnerCampaign4155DisableKeyReplayAndConflict(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4155", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4155", Name: "original", TokenID: "token4155", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4155"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4155"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "other", "key4155"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("payload conflict: %v", err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4155-new"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("new key disabled: %v", err)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable'`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audits %d %v", count, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=?`, owner.Hex()).Scan(&count); err != nil || count != 1 {
		t.Fatalf("ledger %d %v", count, err)
	}
	other := common.HexToAddress("0x1234500000000000000000000000000000001234")
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET owner_address=? WHERE id=?`, other.Hex(), c.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4155"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("former owner replay: %v", err)
	}
}

func TestOwnerCampaign4156DisableKeyLedgerFailureRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4156", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4156", Name: "original", TokenID: "token4156", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_disable_ledger_4156 BEFORE INSERT ON owner_campaign_request_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4156"); err == nil {
		t.Fatal("ledger failure did not fail")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled {
		t.Fatal("disable committed despite ledger failure")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable'`, c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audits %d %v", count, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_disable_ledger_4156`); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4156"); err != nil {
		t.Fatalf("retry after rollback: %v", err)
	}
}
