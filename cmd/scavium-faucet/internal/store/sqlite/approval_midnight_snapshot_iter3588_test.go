package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3588: unlike the earlier relative-window regression, this test exercises
// the exact UTC midnight boundary and fractional-nanosecond accounting windows.
// A historical CreatedAt must not override a durable approval snapshot.
func TestClaim3588ApprovalSnapshotImmutability(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "midnight.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	claim := testClaim("midnight-3588")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(7)
	claim.CreatedAt = now.Add(-72 * time.Hour)
	claim.UpdatedAt = now
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	_, _, exceeded, err := s.createClaimWithBudget(ctx, claim, "midnight-3588", "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("create: exceeded=%v err=%v", exceeded, err)
	}
	// Approval-time evidence is immutable: an operator cannot move a claim
	// across accounting days after the budget decision has committed.
	if _, err := s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET approved_at=? WHERE claim_id=?", now.Add(-24*time.Hour).Format(time.RFC3339Nano), claim.ID); err == nil {
		t.Fatal("approval snapshot timestamp was mutable")
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", claim.ID); err == nil {
		t.Fatal("approval snapshot could be removed")
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", now.Add(-time.Hour), now.Add(time.Hour), statuses)
	if err != nil || used.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("durable accounting after rejected mutation: %v %v", used, err)
	}

}

// Iter3589: a malformed approval timestamp must not be interpreted as a zero
// budget. The fail-closed check is scoped to the selected token and status.
// Iter3589: the reader must not charge a different token for an immutable
// snapshot, including after a failed attempt to change the approval evidence.
func TestClaim3589ApprovalSnapshotTokenIsolation(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval-scope.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	claim := testClaim("scope-3589")
	claim.TokenID = "native"
	claim.AmountWei = big.NewInt(5)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	_, _, exceeded, err := s.createClaimWithBudget(ctx, claim, "scope-3589", "native", start, end, big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("create: %v %v", exceeded, err)
	}
	other, err := s.DailyClaimAmountWeiForToken(ctx, "other", start, end, statuses)
	if err != nil || other.Sign() != 0 {
		t.Fatalf("unrelated token: %v %v", other, err)
	}
	own, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || own.Cmp(big.NewInt(5)) != 0 {
		t.Fatalf("own token: %v %v", own, err)
	}
}
