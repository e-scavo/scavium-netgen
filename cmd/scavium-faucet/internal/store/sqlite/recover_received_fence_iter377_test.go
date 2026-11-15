package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestRecoverReceivedFence377DefersAndResumes(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("recover-fenced-377")
	claim.Status = domain.ClaimStatusReceived
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "received-377", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 1); n != 0 || !errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("expected deferred repair: n=%d err=%v", n, err)
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil || got.Status != domain.ClaimStatusReceived {
		t.Fatalf("mutated during lease: claim=%+v err=%v", got, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 1); n != 1 || err != nil {
		t.Fatalf("repair after release: n=%d err=%v", n, err)
	}
	got, err = s.GetClaim(ctx, claim.ID)
	if err != nil || got.Status != domain.ClaimStatusQueued {
		t.Fatalf("repair not persisted: claim=%+v err=%v", got, err)
	}
}

func TestRecoverReceivedFence378RejectsCorruption(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("recover-corrupt-378")
	claim.Status = domain.ClaimStatusReceived
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='invalid' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 1); n != 0 || err == nil || errors.Is(err, domain.ErrReconciliationFenceActive) {
		t.Fatalf("corrupt lease must be fatal: n=%d err=%v", n, err)
	}
	got, err := s.GetClaim(ctx, claim.ID)
	if err != nil || got.Status != domain.ClaimStatusReceived {
		t.Fatalf("corrupt lease changed claim: %+v %v", got, err)
	}
}

func TestRecoverReceivedFence379CancelledBeforeMutation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if n, err := s.RecoverReceivedClaims(ctx, 1); n != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled recovery: n=%d err=%v", n, err)
	}
	if n, err := s.RecoverReceivedClaims(ctx, 0); n != 0 || !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled zero-limit recovery: n=%d err=%v", n, err)
	}
}
