package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestRecoverReceivedClaimsIter60(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, item := range []struct {
		id     string
		status domain.ClaimStatus
	}{
		{"recover_a", domain.ClaimStatusReceived},
		{"recover_b", domain.ClaimStatusReceived},
		{"recover_sending", domain.ClaimStatusSending},
		{"recover_confirmed", domain.ClaimStatusConfirmed},
	} {
		claim := testClaim(item.id)
		claim.Status = item.status
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := s.RecoverReceivedClaims(ctx, 1); err != nil || n != 1 {
		t.Fatalf("first recovery: %d %v", n, err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 10); err != nil || n != 1 {
		t.Fatalf("second recovery: %d %v", n, err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 10); err != nil || n != 0 {
		t.Fatalf("repeat recovery: %d %v", n, err)
	}
	for _, item := range []struct {
		id   string
		want domain.ClaimStatus
	}{
		{"recover_a", domain.ClaimStatusQueued}, {"recover_b", domain.ClaimStatusQueued},
		{"recover_sending", domain.ClaimStatusSending}, {"recover_confirmed", domain.ClaimStatusConfirmed},
	} {
		claim, err := s.GetClaim(ctx, item.id)
		if err != nil {
			t.Fatal(err)
		}
		if claim.Status != item.want {
			t.Fatalf("%s status = %s, want %s", item.id, claim.Status, item.want)
		}
	}
}
