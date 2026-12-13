package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter3477: both legacy daily-budget entry points must reject negative
// effective limits without persisting a claim; positive limits still work.
func TestClaim3477LegacyNegativeBudgetCannotBecomeUnlimited(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, tc := range []struct {
		name        string
		tokenScoped bool
	}{{"legacy", false}, {"token", true}} {
		t.Run(tc.name, func(t *testing.T) {
			c := testClaim("negative-3477-" + tc.name)
			c.TokenID = "native"
			c.AmountWei = big.NewInt(2)
			var err error
			if tc.tokenScoped {
				_, _, _, err = s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(-1), []domain.ClaimStatus{domain.ClaimStatusQueued})
			} else {
				_, _, _, err = s.CreateClaimWithIdempotencyAndDailyBudget(ctx, c, "", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(-1), []domain.ClaimStatus{domain.ClaimStatusQueued})
			}
			if err == nil {
				t.Fatal("negative budget accepted")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", c.ID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatal("rejected claim persisted")
			}
		})
	}
	c := testClaim("positive-3477")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || exceeded {
		t.Fatalf("valid budget rejected: exceeded=%v err=%v", exceeded, err)
	}
}

// Iter3478: token-scoped accounting must not use a different token to
// calculate the budget than the token written to the requests table.
func TestClaim3478TokenScopedBudgetRejectsMismatchedToken(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "token.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("mismatch-3478")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	_, _, _, err = s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", "different-token", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err == nil {
		t.Fatal("token mismatch accepted")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", c.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("mismatched token persisted")
	}
}
