package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A token change must require both source and destination tokens to be active
// and owned by the authenticated owner at the same atomic SQL boundary.
func TestOwnerCampaign3975RepointRequiresBothActiveTokens(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000003975")
	now := formatTime(time.Now().UTC())
	for _, id := range []string{"source3975", "target3975"} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, id, id, id, owner.Hex(), now, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	c := domain.Campaign{ID: "campaign3975", Name: "original", TokenID: "source3975", Scope: domain.CampaignScopePublic, Enabled: true}
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "actor"); err != nil {
		t.Fatal(err)
	}
	c.TokenID = "target3975"
	c.Name = "repointed"
	for _, inactive := range []string{"source3975", "target3975"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id=?`, inactive); err != nil {
			t.Fatal(err)
		}
		var before, after int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, c.ID).Scan(&before); err != nil {
			t.Fatal(err)
		}
		if _, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "actor"); err == nil {
			t.Fatalf("repoint accepted with inactive %s", inactive)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, c.ID).Scan(&after); err != nil {
			t.Fatal(err)
		}
		if before != after {
			t.Fatalf("audit changed for rejected %s repoint", inactive)
		}
		got, err := s.GetCampaign(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.TokenID != "source3975" || got.Name != "original" {
			t.Fatalf("mutation persisted with inactive %s: %+v", inactive, got)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=1 WHERE id=?`, inactive); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "actor"); err != nil {
		t.Fatalf("valid repoint rejected: %v", err)
	}
}
