package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestClaim3486LegacyWindowMustIncludeApprovalInstant(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy-window-3486.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	for _, tc := range []struct {
		name       string
		start, end time.Time
	}{
		{"past", now.Add(-3 * time.Hour), now.Add(-2 * time.Hour)},
		{"future", now.Add(2 * time.Hour), now.Add(3 * time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := testClaim("legacy-window-3486-" + tc.name)
			claim.TokenID = "native"
			claim.AmountWei = big.NewInt(1)
			_, _, _, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, claim, "", claim.TokenID, tc.start, tc.end, big.NewInt(10), statuses)
			if err == nil {
				t.Fatal("new claim accepted outside accounting window")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", claim.ID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("unexpected persistence: %v count=%d", err, count)
			}
		})
	}
	claim := testClaim("legacy-window-3486-valid")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(1)
	key := "legacy-window-3486-key"
	first, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, claim, key, claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("valid create: %v exceeded=%v", err, exceeded)
	}
	replay, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, claim, key, claim.TokenID, now.Add(-3*time.Hour), now.Add(-2*time.Hour), big.NewInt(10), statuses)
	if err != nil || exceeded || replay.ID != first.ID {
		t.Fatalf("idempotent replay: %v exceeded=%v id=%q", err, exceeded, replay.ID)
	}
}
