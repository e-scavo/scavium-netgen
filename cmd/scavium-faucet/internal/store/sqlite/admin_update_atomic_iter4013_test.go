package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter4013: audited catalog updates are all-or-nothing even if the audit
// storage rejects the write; retry after restoring audit storage succeeds.
func TestAdmin4013TokenUpdateAuditRollbackAndRecovery(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	initial := domain.FaucetTokenCatalogEntry{ID: "token4013", Symbol: "TST", Name: "Before", Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(10)}
	original, err := s.CreateFaucetTokenWithAudit(ctx, initial, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_update_4013 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_update' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	edited := original
	edited.Name = "After"
	edited.AmountWei = big.NewInt(5)
	if _, err := s.UpdateFaucetTokenWithAudit(ctx, edited, "operator"); err == nil {
		t.Fatal("update committed without audit")
	}
	got, err := s.GetFaucetToken(ctx, initial.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Before" || got.AmountWei.Cmp(big.NewInt(1)) != 0 || !got.UpdatedAt.Equal(original.UpdatedAt) {
		t.Fatalf("partial update: %+v", got)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_update_4013`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateFaucetTokenWithAudit(ctx, edited, "operator"); err != nil {
		t.Fatalf("recovery: %v", err)
	}
	got, err = s.GetFaucetToken(ctx, initial.ID)
	if err != nil || got.Name != "After" || got.AmountWei.Cmp(big.NewInt(5)) != 0 {
		t.Fatalf("recovery state: %+v %v", got, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=? AND action='token_update'`, initial.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audits=%d err=%v", count, err)
	}
}
