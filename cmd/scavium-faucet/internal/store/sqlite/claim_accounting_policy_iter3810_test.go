package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3810: legacy approval instants cannot be reconstructed. Accounting must
// use persisted CreatedAt as a compatibility fallback, without rewriting the
// historical record or silently assigning the time of a later migration.
func TestAccounting3810LegacyFallbackDoesNotRewriteHistory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	day := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	at := formatTime(day.Add(2 * time.Hour))
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, "legacy-policy-3810", "0x1111111111111111111111111111111111111111", "SCV", "SCV", "9", string(domain.ClaimStatusReceived), at, at); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		got, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", day, day.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
		if err != nil || got.Cmp(big.NewInt(9)) != 0 {
			t.Fatalf("read %d: usage=%v err=%v", i, got, err)
		}
	}
	var created string
	var isNull int
	if err := s.db.QueryRowContext(ctx, `SELECT created_at, accounting_at_3675 IS NULL FROM requests WHERE id=?`, "legacy-policy-3810").Scan(&created, &isNull); err != nil {
		t.Fatal(err)
	}
	if created != at || isNull != 1 {
		t.Fatalf("historical evidence mutated: created=%q accounting_null=%d", created, isNull)
	}
}
