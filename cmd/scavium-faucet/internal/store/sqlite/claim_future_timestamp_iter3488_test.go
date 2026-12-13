package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestClaim3488FutureTimestampCannotEscapeBudget(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "future3488.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	for _, route := range []string{"campaign-aware", "legacy"} {
		t.Run(route, func(t *testing.T) {
			c := testClaim("future3488-" + route)
			c.TokenID = "native"
			c.AmountWei = big.NewInt(2)
			c.CreatedAt = now.Add(24 * time.Hour)
			c.UpdatedAt = c.CreatedAt
			if route == "campaign-aware" {
				_, _, reason, e := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, statuses)
				if e != nil || reason != "invalid_claim_timestamp" {
					t.Fatalf("unexpected result: reason=%q err=%v", reason, e)
				}
			} else {
				_, _, _, e := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), statuses)
				if e == nil {
					t.Fatal("future-dated claim accepted")
				}
			}
			var count int
			if e := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", c.ID).Scan(&count); e != nil || count != 0 {
				t.Fatalf("unexpected persistence: count=%d err=%v", count, e)
			}
		})
	}
}
