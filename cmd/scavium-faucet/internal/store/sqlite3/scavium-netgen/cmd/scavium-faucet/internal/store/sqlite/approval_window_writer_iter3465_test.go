package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter3465: an approval must not commit evidence with an accounting window
// that excludes the transaction instant. A rejected request leaves no row.
func TestApproval3465WriterRejectsWindowOutsideApprovalInstant(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	for _, tc := range []struct {
		name       string
		start, end time.Time
	}{
		{"past", now.Add(-3 * time.Hour), now.Add(-2 * time.Hour)},
		{"future", now.Add(2 * time.Hour), now.Add(3 * time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := testClaim("window-3465-" + tc.name)
			c.CreatedAt = now
			c.UpdatedAt = now
			c.TokenID = "native"
			c.AmountWei = big.NewInt(2)
			_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, tc.start, tc.end, big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
			if err != nil || reason != "invalid_budget_window" {
				t.Fatalf("unexpected result: reason=%q err=%v", reason, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM requests WHERE id=?", c.ID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatal("rejected claim was persisted")
			}
		})
	}
	c := testClaim("window-3465-valid")
	c.CreatedAt = now
	c.UpdatedAt = now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("valid create: reason=%q err=%v", reason, err)
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatalf("valid evidence: %v", err)
	}
}
