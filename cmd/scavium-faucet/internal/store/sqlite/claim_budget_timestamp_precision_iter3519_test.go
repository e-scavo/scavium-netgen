package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Verify accounting across mixed RFC3339Nano precisions and exact end boundaries.
func TestClaim3519BudgetTimestampPrecision(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "precision.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	base := time.Now().UTC().Truncate(time.Second).Add(-time.Minute)
	for i, d := range []time.Duration{0, time.Nanosecond, 100 * time.Millisecond, 110 * time.Millisecond, 200 * time.Millisecond} {
		c := testClaim("precision-3519-" + string(rune('a'+i)))
		c.TokenID = "native"
		c.AmountWei = big.NewInt(1)
		c.CreatedAt = base.Add(d)
		c.UpdatedAt = c.CreatedAt
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,token_type,token_address,token_decimals,amount_wei,status,reason,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`, c.ID, c.Address.Hex(), c.TokenID, c.TokenSymbol, string(c.TokenType), tokenAddressHex(c.TokenAddress), c.TokenDecimals, "1", string(domain.ClaimStatusQueued), "", formatTime(c.CreatedAt), formatTime(c.UpdatedAt)); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		start, end time.Duration
		want       int64
	}{
		{0, 100 * time.Millisecond, 2},
		{100 * time.Millisecond, 110 * time.Millisecond, 1},
		{110 * time.Millisecond, 200 * time.Millisecond, 1},
		{0, 200 * time.Millisecond, 4},
	} {
		got, err := s.DailyClaimAmountWeiForToken(ctx, "native", base.Add(tc.start), base.Add(tc.end), []domain.ClaimStatus{domain.ClaimStatusQueued})
		if err != nil || got.Cmp(big.NewInt(tc.want)) != 0 {
			t.Fatalf("[%v,%v): got %v want %d err %v", tc.start, tc.end, got, tc.want, err)
		}
	}
	// Iter3520: equivalent instants with non-UTC offsets must be counted by
	// instant, not by their lexical representation.
	offset := base.Add(110 * time.Millisecond).In(time.FixedZone("plus2", 2*3600)).Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=? WHERE id=?`, offset, "precision-3519-d"); err != nil {
		t.Fatal(err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", base.Add(100*time.Millisecond), base.Add(200*time.Millisecond), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Cmp(big.NewInt(2)) != 0 {
		t.Fatalf("offset: %v %v", used, err)
	}

}
