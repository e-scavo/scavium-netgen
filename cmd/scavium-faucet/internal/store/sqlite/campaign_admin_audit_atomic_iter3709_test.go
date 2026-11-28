package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A durable audit failure must roll back the campaign update in the same SQL transaction.
func TestCampaign3709AuditFailureRollsBackAdministrativeEdit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c, err := s.CreateCampaign(ctx, domain.Campaign{ID: "audit-atomic-3709", Name: "Before", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(10), CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_campaign_update_3709 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='campaign_update' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	edit := c
	edit.Name = "After"
	edit.BudgetWei = big.NewInt(5)
	if _, err = s.UpdateCampaignWithAudit(ctx, edit, "operator"); err == nil {
		t.Fatal("update committed despite audit failure")
	}
	got, err := s.GetCampaign(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Before" || got.BudgetWei.Cmp(big.NewInt(10)) != 0 || !got.UpdatedAt.Equal(c.UpdatedAt) {
		t.Fatalf("audit failure changed campaign: %+v", got)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_update' AND target=?`, c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit count=%d err=%v", count, err)
	}
}
