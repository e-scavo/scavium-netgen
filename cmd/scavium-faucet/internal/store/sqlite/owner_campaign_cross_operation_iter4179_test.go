package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestOwnerCampaign4179RequestKeyCannotCrossOperations(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0xabcdef000000000000000000000000000000abcd")
	now := formatTime(time.Now().UTC())
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,owner_address,source,metadata,created_at,updated_at) VALUES (?,?,?,'erc20','0x0000000000000000000000000000000000000001',18,'1','0',1,?,'wallet_registration','',?,?)`, "token4179", "TOK", "Token", owner.Hex(), now, now)
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "campaign4179", Name: "original", TokenID: "token4179", Scope: domain.CampaignScopePublic, Enabled: true}
	created, err := s.CreateOwnerCampaignWithAuditKey(ctx, owner, c, "owner", "shared4179")
	if err != nil {
		t.Fatal(err)
	}
	c.Name = "updated"
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTime(created.UpdatedAt), "shared4179"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("create/update key collision: %v", err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "shared4179"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("create/disable key collision: %v", err)
	}
	updated, err := s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTime(created.UpdatedAt), "update4179")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "update4179"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("update/disable key collision: %v", err)
	}
	if err = s.DisableOwnerCampaignWithAuditKey(ctx, owner, c.ID, "owner", "disable4179"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.UpdateOwnerCampaignWithAuditCASKey(ctx, owner, c, "owner", formatTime(updated.UpdatedAt), "disable4179"); !errors.Is(err, ErrCampaignRequestKeyConflict) {
		t.Fatalf("disable/update key collision: %v", err)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_request_results WHERE owner_address=?`, owner.Hex()).Scan(&count); err != nil || count != 3 {
		t.Fatalf("ledger rows %d %v", count, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action IN ('campaign_create','campaign_update','campaign_disable')`, c.ID).Scan(&count); err != nil || count != 3 {
		t.Fatalf("audit rows %d %v", count, err)
	}
}
