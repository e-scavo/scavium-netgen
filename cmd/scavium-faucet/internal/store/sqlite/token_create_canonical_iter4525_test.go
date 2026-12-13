package sqlite

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestToken4525CreateRejectsNonCanonicalIDWithoutReceipt(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{ID: " token4525 ", Symbol: "TOK", Name: "Token", Type: domain.TokenTypeNative, Enabled: false, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
	if _, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "canonical4525"); err == nil {
		t.Fatal("expected noncanonical ID rejection")
	}
	var n int
	for _, q := range []string{`SELECT COUNT(*) FROM faucet_tokens WHERE id='token4525'`, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='canonical4525'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4525'`} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 0 {
			t.Fatalf("unexpected side effect %q count=%d err=%v", q, n, err)
		}
	}
	token.ID = "token4525"
	first, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "canonical4525")
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "canonical4525")
	if err != nil || !first.UpdatedAt.Equal(again.UpdatedAt) {
		t.Fatalf("valid replay: %v", err)
	}
}
