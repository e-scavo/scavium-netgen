package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestAdmin4542DisableRejectsAliasedIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "tok4542", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "camp4542", Name: "original", TokenID: "tok4542", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner"); err != nil {
		t.Fatal(err)
	}
	for name, run := range map[string]func() error{
		"token":     func() error { return s.DisableTokenWithAudit(ctx, " tok4542 ", "admin") },
		"token_key": func() error { return s.DisableTokenWithAuditKey(ctx, " tok4542 ", "admin", "key4542") },
		"campaign":  func() error { return s.DisableCampaignWithAudit(ctx, " camp4542 ", "admin") },
	} {
		if err := run(); err == nil {
			t.Fatalf("%s accepted alias", name)
		}
	}
	var tokenEnabled, campaignEnabled, receipts, audits int
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id='tok4542'`).Scan(&tokenEnabled); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT enabled FROM campaigns WHERE id='camp4542'`).Scan(&campaignEnabled); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='key4542'`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action IN ('token_disable','campaign_disable')`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if tokenEnabled != 1 || campaignEnabled != 1 || receipts != 0 || audits != 0 {
		t.Fatalf("side effects: token=%d campaign=%d receipts=%d audits=%d", tokenEnabled, campaignEnabled, receipts, audits)
	}
}
