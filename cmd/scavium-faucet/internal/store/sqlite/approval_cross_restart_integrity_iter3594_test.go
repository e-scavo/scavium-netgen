package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3594: verify the accounting boundary is durable across independent
// writers and restart, including a rejected second approval. A historical
// creation timestamp is audit data and must never shift the approval charge.
func TestClaim3594CrossWriterRejectedApprovalLeavesNoDurableArtifacts(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "cross-writer-restart.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	a := testClaim("cross-3594-legacy")
	a.TokenID = "native"
	a.AmountWei = big.NewInt(8)
	a.CreatedAt = now.Add(-72 * time.Hour)
	a.UpdatedAt = now
	_, _, exceeded, err := s.createClaimWithBudget(ctx, a, "cross-3594-legacy", "native", start, end, big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("legacy approval: %v %v", exceeded, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	b := testClaim("cross-3594-policy")
	b.TokenID = "native"
	b.AmountWei = big.NewInt(3)
	b.CreatedAt = now.Add(-48 * time.Hour)
	b.UpdatedAt = now
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, b, "cross-3594-policy", "native", start, end, big.NewInt(10), "", nil, statuses)
	if err != nil {
		t.Fatal(err)
	}
	if reason == "" {
		t.Fatal("over-budget policy approval was accepted")
	}
	for _, id := range []string{b.ID} {
		var requests, snapshots int
		if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", id).Scan(&requests); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", id).Scan(&snapshots); err != nil {
			t.Fatal(err)
		}
		if requests != 0 || snapshots != 0 {
			t.Fatalf("rejected approval left artifacts: requests=%d snapshots=%d", requests, snapshots)
		}
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(8)) != 0 {
		t.Fatalf("approval consumption: %v %v", used, err)
	}
	old, err := s.DailyClaimAmountWeiForToken(ctx, "native", a.CreatedAt.Add(-time.Minute), a.CreatedAt.Add(time.Minute), statuses)
	if err != nil || old.Sign() != 0 {
		t.Fatalf("historical creation charged: %v %v", old, err)
	}
}
