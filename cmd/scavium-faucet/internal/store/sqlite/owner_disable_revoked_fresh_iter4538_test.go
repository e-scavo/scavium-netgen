package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestOwnerCampaign4538FreshDisablePermittedWhenTokenInactive(t *testing.T) {
	for _, keyed := range []bool{false, true} {
		s := openTempStore(t)
		ctx := context.Background()
		owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
		now := formatTime(time.Now().UTC())
		if _, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4538", "TOK", "Token", owner.Hex(), now, now); err != nil {
			t.Fatal(err)
		}
		c := domain.Campaign{ID: "campaign4538", Name: "original", TokenID: "token4538", Scope: domain.CampaignScopePublic, Enabled: true}
		if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id=?`, c.TokenID); err != nil {
			t.Fatal(err)
		}
		var err error
		if keyed {
			err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "key4538")
		} else {
			err = s.DisableOwnerCampaignWithAudit(ctx, owner, c.ID, "owner")
		}
		// 5509: since Iter5031, a verified owner may disable a campaign
		// after its token becomes inactive: this only reduces exposure.
		if err != nil {
			t.Fatalf("keyed=%v: inactive token owner disable: %v", keyed, err)
		}
		var enabled, receipts, audits int
		if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id=?`, c.ID).Scan(&enabled); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE request_key='key4538'`).Scan(&receipts); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_disable'`, c.ID).Scan(&audits); err != nil {
			t.Fatal(err)
		}
		wantReceipts := 0
		if keyed {
			wantReceipts = 1
		}
		if enabled != 0 || receipts != wantReceipts || audits != 1 {
			t.Fatalf("keyed=%v enabled=%d receipts=%d audits=%d", keyed, enabled, receipts, audits)
		}
		s.Close()
	}
}
