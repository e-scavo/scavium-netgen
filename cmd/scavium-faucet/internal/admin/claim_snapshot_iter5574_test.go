package admin

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A listing is informational, not an administrative mutation API.
func TestIter5574ClaimListSnapshotCannotBypassTransitions(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	next := time.Now().UTC().Add(time.Hour)
	s.AddClaim(domain.Claim{ID: "admin-5574", Status: domain.ClaimStatusFailed, AmountWei: big.NewInt(27), NextAttemptAt: &next,
		Transaction: &domain.Transaction{ValueWei: big.NewInt(27)}, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()})
	list, err := s.ListClaims(ctx, 10, 0)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v / %d", err, len(list))
	}
	list[0].AmountWei.SetInt64(0)
	list[0].Transaction.ValueWei.SetInt64(0)
	*list[0].NextAttemptAt = list[0].NextAttemptAt.Add(72 * time.Hour)
	list[0].Status = domain.ClaimStatusConfirmed
	if err := s.RetryClaim(ctx, "admin-5574", "operator"); err != nil {
		t.Fatalf("unaudited list mutation blocked legitimate retry: %v", err)
	}
	after, ok, err := s.GetClaim(ctx, "admin-5574")
	if err != nil || !ok || after.Status != domain.ClaimStatusQueued || after.NextAttemptAt != nil || after.AmountWei.Cmp(big.NewInt(27)) != 0 || after.Transaction.ValueWei.Cmp(big.NewInt(27)) != 0 {
		t.Fatalf("retry committed corrupted economic snapshot: %+v / %v", after, err)
	}
	if err := s.CancelClaim(ctx, "admin-5574", "operator"); err != nil {
		t.Fatal(err)
	}
	final, ok, err := s.GetClaim(ctx, "admin-5574")
	if err != nil || !ok || final.Status != domain.ClaimStatusRejected || final.AmountWei.Cmp(big.NewInt(27)) != 0 {
		t.Fatalf("cancel after retry: %+v / %v", final, err)
	}
	if got := len(s.auditLog.Recent(10)); got != 2 {
		t.Fatalf("expected only retry+cancel audits, got %d", got)
	}
}
