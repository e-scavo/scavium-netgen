package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Rejected schedule changes must leave both the campaign and its audit trail untouched.
func TestOwnerCampaign990InvalidScheduleRollsBackWithoutAudit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x0000000000000000000000000000000000001234")
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id, symbol, name, token_type, token_address, decimals, amount_wei, daily_budget_wei, enabled, owner_address, source, metadata, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, ?, ?)`, "t990", "T990", "Test", "erc20", "0x0000000000000000000000000000000000000001", 18, "1", "0", owner.Hex(), "wallet_registration", "", formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	c := domain.Campaign{ID: "c990", Name: "original", TokenID: "t990", Scope: domain.CampaignScopePublic, Enabled: false}
	if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, c, "admin"); err != nil {
		t.Fatal(err)
	}
	var auditBefore int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target = ?`, c.ID).Scan(&auditBefore); err != nil {
		t.Fatal(err)
	}
	start := now.Add(time.Hour)
	end := start
	c.Name = "should-not-persist"
	c.Enabled = true
	c.StartsAt = &start
	c.EndsAt = &end
	if _, err := s.UpdateOwnerCampaignWithAudit(ctx, owner, c, "admin"); err == nil {
		t.Fatal("invalid schedule accepted")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "original" || got.Enabled {
		t.Fatalf("failed mutation persisted: %+v", got)
	}
	var auditAfter int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target = ?`, c.ID).Scan(&auditAfter); err != nil {
		t.Fatal(err)
	}
	if auditAfter != auditBefore {
		t.Fatalf("audit count changed after rejected mutation: %d -> %d", auditBefore, auditAfter)
	}
}
