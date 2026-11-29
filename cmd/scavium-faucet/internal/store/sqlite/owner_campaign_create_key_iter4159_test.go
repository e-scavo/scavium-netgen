package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestOwnerCampaign4159CreateKeyReplayRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4159", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4159", Name: "original", TokenID: "token4159", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_create_ledger_4159 BEFORE INSERT ON owner_campaign_request_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4159"); err == nil {
		t.Fatal("expected ledger failure")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE id=?`, c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("campaign rollback %d %v", count, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit rollback %d %v", count, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_create_ledger_4159`); err != nil {
		t.Fatal(err)
	}
	first, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4159")
	if err != nil {
		t.Fatal(err)
	}
	replay, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4159")
	if err != nil {
		t.Fatal(err)
	}
	if !replay.CreatedAt.Equal(first.CreatedAt) || !replay.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("replay mismatch: %#v %#v", first, replay)
	}
	c.Name = "different"
	if _, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4159"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("expected conflict: %v", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_create'`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit count %d %v", count, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=?`, owner.Hex()).Scan(&count); err != nil || count != 1 {
		t.Fatalf("ledger count %d %v", count, err)
	}
	other := common.HexToAddress("0x1234500000000000000000000000000000001234")
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET owner_address=? WHERE id=?`, other.Hex(), c.ID); err != nil {
		t.Fatal(err)
	}
	c.Name = "original"
	if _, err = s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "key4159"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("former owner replay: %v", err)
	}
}
