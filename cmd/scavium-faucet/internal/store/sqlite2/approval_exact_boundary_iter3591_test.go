package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3591: derive the exact instant from the immutable approval evidence.
// This tests nanosecond half-open bounds without rewriting a protected snapshot
// or relying on the machine clock being near midnight.
func TestClaim3591ApprovalExactNanosecondBoundaryAfterRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "exact-boundary.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	claim := testClaim("exact-3591")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(9)
	claim.CreatedAt = now.Add(-72 * time.Hour)
	claim.UpdatedAt = now
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "exact-3591", "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("approval: %s %v", reason, err)
	}
	var raw string
	if err := s.db.QueryRowContext(ctx, "SELECT approved_at FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", claim.ID).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	approved, err := parseTime(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cases := []struct {
		name       string
		start, end time.Time
		want       int64
	}{
		{"start inclusive", approved, approved.Add(time.Nanosecond), 9},
		{"end exclusive", approved.Add(-time.Nanosecond), approved, 0},
		{"preceding nanosecond", approved.Add(-time.Nanosecond), approved.Add(time.Nanosecond), 9},
		{"following nanosecond", approved.Add(time.Nanosecond), approved.Add(2 * time.Nanosecond), 0},
		{"offset equivalent", approved.In(time.FixedZone("plus-two", 2*3600)), approved.Add(time.Nanosecond).In(time.FixedZone("minus-five", -5*3600)), 9},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.DailyClaimAmountWeiForToken(ctx, "native", tc.start, tc.end, statuses)
			if err != nil || got.Cmp(big.NewInt(tc.want)) != 0 {
				t.Fatalf("usage=%v want=%d err=%v", got, tc.want, err)
			}
		})
	}
}

// Iter3592: the old creation date must remain historical audit evidence while
// the immutable approval date determines consumption, even for narrow windows.
func TestClaim3592HistoricalCreatedAtDoesNotLeakIntoAccounting(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "separate.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("separate-3592")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	c.CreatedAt = now.Add(-48 * time.Hour)
	c.UpdatedAt = now
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "separate-3592", "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("approval: %s %v", reason, err)
	}
	old, err := s.DailyClaimAmountWeiForToken(ctx, "native", c.CreatedAt.Add(-time.Minute), c.CreatedAt.Add(time.Minute), statuses)
	if err != nil || old.Sign() != 0 {
		t.Fatalf("historical date charged: %v %v", old, err)
	}
	saved, err := s.GetClaim(ctx, c.ID)
	if err != nil || !saved.CreatedAt.Equal(c.CreatedAt) {
		t.Fatalf("audit creation changed: %v %v", saved.CreatedAt, err)
	}
}
