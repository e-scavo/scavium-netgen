package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4134EquivalentRFC3339Versions(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4134", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4134", Name: "original", TokenID: "token4134", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "owner")
	if err != nil {
		t.Fatal(err)
	}
	// Same instant with a different timezone and fractional formatting.
	equivalent := created.UpdatedAt.In(time.FixedZone("offset", 2*3600)).Format(time.RFC3339Nano)
	c.Name = "revision"
	updated, err := s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", equivalent)
	if err != nil {
		t.Fatalf("equivalent version rejected: %v", err)
	}
	if updated.Name != "revision" {
		t.Fatal(updated.Name)
	}
	_, err = s.UpdateOwnerCampaignWithAuditCAS(ctx, owner, c, "owner", equivalent)
	if !errors.Is(err, ErrCampaignVersionConflict) {
		t.Fatalf("stale equivalent version: %v", err)
	}
	var audits int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='campaign_update'`, c.ID).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("audits=%d err=%v", audits, err)
	}
}
