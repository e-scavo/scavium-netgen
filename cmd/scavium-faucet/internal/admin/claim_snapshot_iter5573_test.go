package admin

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A read-only admin snapshot must not be a mutable handle into payment state.
func TestIter5573AdminClaimInputAndReadSnapshotsAreIndependent(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	next := time.Now().UTC().Add(time.Hour)
	original := domain.Claim{
		ID: "claim-5573", Status: domain.ClaimStatusFailed,
		AmountWei: big.NewInt(27), NextAttemptAt: &next,
		Transaction: &domain.Transaction{ValueWei: big.NewInt(27)},
		CreatedAt:   time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	s.AddClaim(original)
	original.AmountWei.SetInt64(999)
	*original.NextAttemptAt = original.NextAttemptAt.Add(24 * time.Hour)
	original.Transaction.ValueWei.SetInt64(999)

	got, ok, err := s.GetClaim(ctx, "claim-5573")
	if err != nil || !ok {
		t.Fatalf("claim absent: %v", err)
	}
	assertClaim5573(t, got)
	got.AmountWei.SetInt64(88)
	got.Transaction.ValueWei.SetInt64(88)
	*got.NextAttemptAt = got.NextAttemptAt.Add(5 * time.Hour)
	reread, ok, err := s.GetClaim(ctx, "claim-5573")
	if err != nil || !ok {
		t.Fatalf("claim absent after mutation: %v", err)
	}
	assertClaim5573(t, reread)
	if len(s.auditLog.Recent(5)) != 0 {
		t.Fatal("unaudited claim mutation")
	}
}

func assertClaim5573(t *testing.T, got domain.Claim) {
	t.Helper()
	if got.AmountWei == nil || got.AmountWei.Cmp(big.NewInt(27)) != 0 || got.Transaction == nil || got.Transaction.ValueWei == nil || got.Transaction.ValueWei.Cmp(big.NewInt(27)) != 0 || got.NextAttemptAt == nil || got.NextAttemptAt.After(time.Now().UTC().Add(2*time.Hour)) {
		t.Fatalf("claim economic or schedule state modified without authorization: %+v", got)
	}
}
