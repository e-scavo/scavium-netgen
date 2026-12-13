package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaim3617TokenScopedUsageRejectsBlankIdentifier(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "token-scope.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	c := testClaim("scope-3617")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(7)
	c.CreatedAt = now
	c.UpdatedAt = now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "scope-3617", "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("create: %q %v", reason, err)
	}
	for _, token := range []string{"", "  ", "\t\n"} {
		if amount, err := s.DailyClaimAmountWeiForToken(ctx, token, now.Add(-time.Hour), now.Add(time.Hour), statuses); err == nil || amount != nil {
			t.Fatalf("blank token %q: amount=%v err=%v", token, amount, err)
		}
	}
	if amount, err := s.DailyClaimAmountWeiForToken(ctx, " native ", now.Add(-time.Hour), now.Add(time.Hour), statuses); err == nil || amount != nil {
		t.Fatalf("noncanonical token accepted: %v %v", amount, err)
	}
	got, err := s.DailyClaimAmountWeiForToken(ctx, "native", now.Add(-time.Hour), now.Add(time.Hour), statuses)
	if err != nil || got.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("scoped: %v %v", got, err)
	}
	all, err := s.DailyClaimAmountWei(ctx, now.Add(-time.Hour), now.Add(time.Hour), statuses)
	if err != nil || all.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("unscoped: %v %v", all, err)
	}
}
