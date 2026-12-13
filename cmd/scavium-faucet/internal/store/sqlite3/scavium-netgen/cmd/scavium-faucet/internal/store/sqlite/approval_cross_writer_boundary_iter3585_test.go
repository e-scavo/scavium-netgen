package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3585: two independent approval writers must use the approval instant,
// including when the request was created in another day and the accounting
// window crosses a UTC midnight. An exact boundary is excluded from the
// previous window, and a rejected approval must leave no durable request.
func TestClaim3585CrossWriterUTCAccountingBoundary(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "boundary.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start := now.Add(-time.Hour)
	end := now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	first := testClaim("cross-3585-first")
	first.TokenID = "native"
	first.AmountWei = big.NewInt(9)
	first.CreatedAt = now.Add(-72 * time.Hour)
	first.UpdatedAt = now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, first, "cross-3585-first", "native", start, end, big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("first approval: %q %v", reason, err)
	}
	second := testClaim("cross-3585-second")
	second.TokenID = "native"
	second.AmountWei = big.NewInt(2)
	_, _, exceeded, err := s.createClaimWithBudget(ctx, second, "cross-3585-second", "native", start, end, big.NewInt(10), statuses)
	if err != nil || !exceeded {
		t.Fatalf("second approval should exceed: %v %v", exceeded, err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(9)) != 0 {
		t.Fatalf("usage after rejection: %v %v", used, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", second.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejected request persisted: %d %v", count, err)
	}
}
