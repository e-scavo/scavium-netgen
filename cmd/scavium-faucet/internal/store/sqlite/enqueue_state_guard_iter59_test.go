package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestEnqueueDoesNotResurrectTerminalOrInFlightClaimsIter59(t *testing.T) {
	for _, status := range []domain.ClaimStatus{domain.ClaimStatusSending, domain.ClaimStatusSent, domain.ClaimStatusConfirmed, domain.ClaimStatusRejected, domain.ClaimStatusFailed} {
		t.Run(string(status), func(t *testing.T) {
			store := openTempStore(t)
			defer store.Close()
			claim := testClaim("guard_" + string(status))
			claim.Status = status
			if _, err := store.CreateClaim(context.Background(), claim); err != nil {
				t.Fatal(err)
			}
			if err := store.Enqueue(context.Background(), claim.ID); err == nil {
				t.Fatal("enqueue unexpectedly accepted non-received claim")
			}
			got, err := store.GetClaim(context.Background(), claim.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != status {
				t.Fatalf("status changed from %s to %s", status, got.Status)
			}
		})
	}
}

func TestEnqueueIdempotentAndMissingIter59(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	ctx := context.Background()
	claim := testClaim("guard_repeat")
	claim.Status = domain.ClaimStatusReceived
	if _, err := store.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if err := store.Enqueue(ctx, claim.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.Enqueue(ctx, claim.ID); err != nil {
		t.Fatalf("repeat enqueue: %v", err)
	}
	got, err := store.GetClaim(ctx, claim.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusQueued {
		t.Fatalf("status = %s", got.Status)
	}
	if err := store.Enqueue(ctx, "missing_iter59"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing claim: %v", err)
	}
}
