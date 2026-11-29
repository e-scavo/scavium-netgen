package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestOwnerCampaign4538FreshDisableRequiresActiveToken(t *testing.T) {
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
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("keyed=%v: %v", keyed, err)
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
		if enabled != 1 || receipts != 0 || audits != 0 {
			t.Fatalf("keyed=%v enabled=%d receipts=%d audits=%d", keyed, enabled, receipts, audits)
		}
		s.Close()
	}
}
