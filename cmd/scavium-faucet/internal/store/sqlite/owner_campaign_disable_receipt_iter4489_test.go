package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwner4489DisableReceiptRejectsLaterMutation(t *testing.T) {
	for _, mutation := range []string{"reactivate", "edit-disabled"} {
		t.Run(mutation, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
			now := formatTime(time.Now().UTC())
			_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4489", "TOK", "Token", owner.Hex(), now, now)
			if err != nil {
				t.Fatal(err)
			}
			c := domain.Campaign{ID: "campaign4489", Name: "original", TokenID: "token4489", Scope: domain.CampaignScopePublic, Enabled: true}
			if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
				t.Fatal(err)
			}
			if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4489"); err != nil {
				t.Fatal(err)
			}
			if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4489"); err != nil {
				t.Fatalf("immediate replay: %v", err)
			}
			enabled := 0
			if mutation == "reactivate" {
				enabled = 1
			}
			if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=?, updated_at='2099-01-01T00:00:00Z' WHERE id=?`, enabled, c.ID); err != nil {
				t.Fatal(err)
			}
			if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4489"); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
				t.Fatalf("stale replay accepted: %v", err)
			}
			var n int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key='key4489'`).Scan(&n); err != nil || n != 1 {
				t.Fatalf("receipts %d: %v", n, err)
			}
		})
	}
}

func TestOwner4491OldDisableReceiptStaysStaleAfterNewDisable(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4491", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4491", Name: "original", TokenID: "token4491", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err = s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "old4491"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1,updated_at='2099-01-01T00:00:00Z' WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "new4491"); err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "old4491"); !errors.Is(err, ErrCampaignDisableReplayStale4431) {
		t.Fatalf("old receipt accepted: %v", err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "new4491"); err != nil {
		t.Fatalf("new receipt failed: %v", err)
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_disable' AND target=?`, c.ID).Scan(&n); err != nil || n != 2 {
		t.Fatalf("audits %d: %v", n, err)
	}
}
