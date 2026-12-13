package sqlite

import (
	"context"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestToken4526UpdateRejectsNonCanonicalIDWithoutAudit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{ID: "token4526", Symbol: "TOK", Name: "Token", Type: domain.TokenTypeNative, Enabled: false, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0)}
	if _, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "create4526"); err != nil {
		t.Fatal(err)
	}
	token.ID = " token4526 "
	for _, key := range []string{"", "update4526"} {
		var err error
		if key == "" {
			_, err = s.UpdateFaucetTokenWithAudit(ctx, token, "operator")
		} else {
			_, err = s.UpdateFaucetTokenWithAuditKey(ctx, token, "operator", key)
		}
		if err == nil {
			t.Fatalf("noncanonical update accepted key=%q", key)
		}
	}
	var n int
	for _, q := range []string{`SELECT COUNT(*) FROM admin_audit_logs WHERE target='token4526' AND action='token_update'`, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='update4526'`} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 0 {
			t.Fatalf("side effect %q count=%d err=%v", q, n, err)
		}
	}
}
