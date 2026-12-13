package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestApproval3466WriterRejectsInvalidStatusEvidence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, tc := range []struct {
		name     string
		statuses []domain.ClaimStatus
	}{
		{"duplicate", []domain.ClaimStatus{domain.ClaimStatusQueued, domain.ClaimStatusQueued}},
		{"unknown", []domain.ClaimStatus{domain.ClaimStatus("unrecognized_3466")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testClaim("statuses-3466-" + tc.name)
			c.TokenID = "native"
			c.AmountWei = big.NewInt(2)
			_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, tc.statuses)
			if err != nil || reason != "invalid_budget_statuses" {
				t.Fatalf("unexpected result %q %v", reason, err)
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
	c := testClaim("statuses-3466-valid")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("valid create %q %v", reason, err)
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
}
