package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaim3641BudgetWriterRejectsNoncanonicalTokenBeforeInsert(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "canonical-token.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, tc := range []struct{ name, scope, persisted string }{
		{"both padded", " native ", " native "},
		{"scope padded", " native ", "native"},
		{"claim padded", "native", " native "},
		{"blank padded", "  ", "  "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testClaim("canonical-3641-" + tc.name)
			c.TokenID = tc.persisted
			c.AmountWei = big.NewInt(1)
			c.CreatedAt, c.UpdatedAt = now, now
			_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(context.Background(), c, "scope-3641-"+strings.ReplaceAll(tc.name, " ", "-"), tc.scope, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
			if err != nil || reason != "invalid_token" {
				t.Fatalf("reason=%q err=%v", reason, err)
			}
			if _, err := s.GetClaim(context.Background(), c.ID); err == nil {
				t.Fatal("invalid claim persisted")
			}
		})
	}
	// Iter3642: rejected noncanonical writes must leave the canonical budget
	// untouched, so a subsequent valid approval can consume the full cap.
	used, err := s.DailyClaimAmountWeiForToken(context.Background(), "native", now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Sign() != 0 {
		t.Fatalf("rejected writes consumed budget: used=%v err=%v", used, err)
	}
	valid := testClaim("canonical-3642-valid")
	valid.TokenID = "native"
	valid.AmountWei = big.NewInt(10)
	valid.CreatedAt, valid.UpdatedAt = now, now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(context.Background(), valid, valid.ID, "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("valid approval reason=%q err=%v", reason, err)
	}
	used, err = s.DailyClaimAmountWeiForToken(context.Background(), "native", now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || used.Cmp(big.NewInt(10)) != 0 {
		t.Fatalf("valid approval usage=%v err=%v", used, err)
	}
}
