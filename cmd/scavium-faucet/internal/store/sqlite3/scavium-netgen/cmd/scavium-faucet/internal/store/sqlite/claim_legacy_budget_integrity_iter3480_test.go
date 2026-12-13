package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestClaim3480LegacyBudgetWindowAndStatusIntegrity(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy-integrity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	good := []domain.ClaimStatus{domain.ClaimStatusQueued}
	cases := []struct {
		name       string
		start, end time.Time
		statuses   []domain.ClaimStatus
	}{
		{"missing-start", time.Time{}, now.Add(time.Hour), good},
		{"missing-end", now.Add(-time.Hour), time.Time{}, good},
		{"reversed", now.Add(time.Hour), now.Add(-time.Hour), good},
		{"duplicate-status", now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatusQueued, domain.ClaimStatusQueued}},
		{"unknown-status", now.Add(-time.Hour), now.Add(time.Hour), []domain.ClaimStatus{domain.ClaimStatus("invalid3481")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := testClaim("legacy-3480-" + tc.name)
			c.TokenID = "native"
			c.AmountWei = big.NewInt(2)
			_, _, _, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "", c.TokenID, tc.start, tc.end, big.NewInt(100), tc.statuses)
			if err == nil {
				t.Fatal("malformed accounting evidence accepted")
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
	c := testClaim("legacy-3480-valid")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	_, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "replay3480", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), good)
	if err != nil || exceeded {
		t.Fatalf("valid claim rejected: %v %v", exceeded, err)
	}
	replay, _, exceeded, err := s.CreateClaimWithIdempotencyAndDailyBudgetForToken(ctx, c, "replay3480", c.TokenID, time.Time{}, time.Time{}, big.NewInt(100), good)
	if err != nil || exceeded || replay.ID != c.ID {
		t.Fatalf("idempotent replay failed: %v %v %+v", exceeded, err, replay)
	}
}
