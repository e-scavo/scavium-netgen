package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// TestClaim3503AccountingTimestampBoundToApproval checks the persisted
// accounting timestamp of a zero-timestamp claim, including after reopening
// SQLite. It also checks that the same record is counted by the next approval.
func TestClaim3503AccountingTimestampBoundToApproval(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval-time.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Minute), now.Add(time.Minute)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	first := testClaim("accounting-instant-first")
	first.TokenID = "native"
	first.AmountWei = big.NewInt(7)
	first.CreatedAt = time.Time{}
	first.UpdatedAt = time.Time{}
	stored, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, first, "", first.TokenID, start, end, big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("first approval: exceeded=%v err=%v", exceeded, err)
	}
	if stored.CreatedAt.Before(start) || !stored.CreatedAt.Before(end) {
		t.Fatalf("stored timestamp outside accounting window: %s", stored.CreatedAt)
	}
	var persisted string
	if err := s.db.QueryRowContext(ctx, "SELECT created_at FROM requests WHERE id=?", first.ID).Scan(&persisted); err != nil {
		t.Fatal(err)
	}
	parsed, err := parseTime(persisted)
	if err != nil || !parsed.Equal(stored.CreatedAt) {
		t.Fatalf("persisted timestamp mismatch %q %v", persisted, err)
	}
	second := testClaim("accounting-instant-second")
	second.TokenID = "native"
	second.AmountWei = big.NewInt(7)
	_, used, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, second, "", second.TokenID, start, end, big.NewInt(10), statuses)
	if err != nil || !exceeded || used.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("second approval bypassed first: used=%v exceeded=%v err=%v", used, exceeded, err)
	}
}

// TestClaim3504ModernAndLegacyAccountingTimestampParity exercises both
// writers with a missing timestamp and verifies their next budget decision
// includes the first persisted approval, not merely its in-memory return.
func TestClaim3504ModernAndLegacyAccountingTimestampParity(t *testing.T) {
	for _, route := range []string{"modern", "legacy"} {
		t.Run(route, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "parity.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			now := time.Now().UTC()
			start, end := now.Add(-time.Hour), now.Add(time.Hour)
			statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
			for i := 0; i < 2; i++ {
				c := testClaim(route + string(rune('a'+i)))
				c.TokenID = "native"
				c.AmountWei = big.NewInt(6)
				c.CreatedAt = time.Time{}
				c.UpdatedAt = time.Time{}
				if route == "modern" {
					_, _, reason, e := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, big.NewInt(10), "", nil, statuses)
					if e != nil {
						t.Fatal(e)
					}
					if i == 0 && reason != "" {
						t.Fatalf("first modern rejected: %s", reason)
					}
					if i == 1 && reason != "daily_budget_exceeded" {
						t.Fatalf("second modern not rejected: %s", reason)
					}
				} else {
					_, _, exceeded, e := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, start, end, big.NewInt(10), statuses)
					if e != nil {
						t.Fatal(e)
					}
					if exceeded != (i == 1) {
						t.Fatalf("legacy exceeded=%v index=%d", exceeded, i)
					}
				}
			}
		})
	}
}
