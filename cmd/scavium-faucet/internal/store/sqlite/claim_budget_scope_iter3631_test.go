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

func TestClaim3631ScopedLegacyBudgetRejectsBlankToken(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "scope3631.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	claim := testClaim("scope-3631")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(3)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	for _, token := range []string{"", " ", "\t\n"} {
		_, _, _, err = s.CreateClaimWithIdempotencyAndDailyBudgetForToken(context.Background(), claim, "scope-3631", token, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), statuses)
		if err == nil || !strings.Contains(err.Error(), "token id required") {
			t.Fatalf("token %q: %v", token, err)
		}
	}
	used, err := s.DailyClaimAmountWei(context.Background(), now.Add(-time.Hour), now.Add(time.Hour), statuses)
	if err != nil || used.Sign() != 0 {
		t.Fatalf("unexpected write: %v %v", used, err)
	}
}

func TestClaim3632ScopedLegacyBudgetRejectsTokenAlias(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "scope3632.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	claim := testClaim("scope-3632")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(3)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(context.Background(), claim, "scope-3632", " native ", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), statuses)
	if err == nil || exceeded {
		t.Fatalf("token alias must be rejected: exceeded=%v err=%v", exceeded, err)
	}
	used, err := s.DailyClaimAmountWeiForToken(context.Background(), "native", now.Add(-time.Hour), now.Add(time.Hour), statuses)
	if err != nil || used.Sign() != 0 {
		t.Fatalf("used: %v %v", used, err)
	}
}

func TestClaim3633ScopedLegacyBudgetRejectsNoncanonicalClaimToken(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "scope3633.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	claim := testClaim("scope-3633")
	claim.TokenID = " native "
	claim.AmountWei = big.NewInt(3)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	_, _, _, err = s.CreateClaimWithIdempotencyAndDailyBudgetForToken(context.Background(), claim, "scope-3633", "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err == nil || !strings.Contains(err.Error(), "token mismatch") {
		t.Fatalf("noncanonical persisted token: %v", err)
	}
}
