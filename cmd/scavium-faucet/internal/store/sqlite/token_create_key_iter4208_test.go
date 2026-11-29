package sqlite

import (
	"context"
	"errors"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestToken4208CreateDurableReplayConflictRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{ID: "create4208", Symbol: "TST", Name: "Created", Type: domain.TokenTypeNative, Enabled: true, Source: "admin", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
	first, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "create4208key")
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "create4208key")
	if err != nil || !first.CreatedAt.Equal(again.CreatedAt) {
		t.Fatalf("replay %v %v %v", err, first, again)
	}
	changed := token
	changed.Name = "Changed"
	if _, err = s.CreateFaucetTokenWithAuditKey(ctx, changed, "operator", "create4208key"); !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("conflict %v", err)
	}
	if err = s.DisableTokenWithAuditKey(ctx, token.ID, "operator", "create4208key"); !errors.Is(err, ErrAdminTokenRequestKeyConflict) {
		t.Fatalf("cross operation %v", err)
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='create4208' AND action='token_create'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_create4208 BEFORE INSERT ON admin_token_request_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	token.ID = "create4208rollback"
	if _, err = s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "create4208rollback"); err == nil {
		t.Fatal("expected rollback")
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens WHERE id='create4208rollback'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("token rollback %d %v", n, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='create4208rollback'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("audit rollback %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_create4208`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "create4208rollback"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE faucet_tokens SET name='modified',updated_at=? WHERE id='create4208'`, formatTime(time.Now().UTC().Add(time.Second))); err != nil {
		t.Fatal(err)
	}
	token.ID = "create4208"
	if _, err = s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "create4208key"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("stale replay %v", err)
	}
}
