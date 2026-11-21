package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter1513InMemoryReadEndpointsRespectCancellation(t *testing.T) {
	s := NewInMemoryReadService(testConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	checks := []struct {
		name string
		run  func() error
	}{
		{"status", func() error { _, e := s.Status(ctx); return e }},
		{"config", func() error { _, e := s.Config(ctx); return e }},
		{"tokens", func() error { _, e := s.Tokens(ctx); return e }},
		{"address-status", func() error { _, e := s.AddressStatus(ctx, common.Address{}); return e }},
		{"get-claim", func() error { _, _, e := s.GetClaim(ctx, "missing"); return e }},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			if e := tc.run(); !errors.Is(e, context.Canceled) {
				t.Fatalf("expected canceled, got %v", e)
			}
		})
	}
}

func TestIter1514InMemoryCreateClaimCanceledBeforeMutation(t *testing.T) {
	s := NewInMemoryReadService(testConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, e := s.CreateClaim(ctx, ClaimRequest{Address: common.Address{1}, IdempotencyKey: "cancelled"})
	if !errors.Is(e, context.Canceled) {
		t.Fatalf("expected canceled, got %v", e)
	}
	if len(s.claimsByID) != 0 || len(s.claimIDsByIdem) != 0 {
		t.Fatal("canceled claim mutated state")
	}
}

func TestIter1515InMemoryCreateClaimCanceledDuringIDGeneration(t *testing.T) {
	s := NewInMemoryReadService(testConfig())
	ctx, cancel := context.WithCancel(context.Background())
	s.SetClaimIDGenerator(func() (string, error) { cancel(); return "generated", nil })
	_, e := s.CreateClaim(ctx, ClaimRequest{Address: common.Address{1}, IdempotencyKey: "cancelled"})
	if !errors.Is(e, context.Canceled) {
		t.Fatalf("expected canceled, got %v", e)
	}
	if len(s.claimsByID) != 0 || len(s.claimIDsByIdem) != 0 {
		t.Fatal("canceled claim mutated state")
	}
}

func TestIter1516InMemoryChallengeCanceledBeforeInsert(t *testing.T) {
	s := NewInMemoryReadService(testConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, e := s.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: common.Address{1}})
	if !errors.Is(e, context.Canceled) {
		t.Fatalf("expected canceled, got %v", e)
	}
	if len(s.walletChallenges) != 0 {
		t.Fatal("canceled challenge inserted")
	}
}

func TestIter1517InMemoryChallengeCanceledDuringClock(t *testing.T) {
	s := NewInMemoryReadService(testConfig())
	ctx, cancel := context.WithCancel(context.Background())
	s.now = func() time.Time { cancel(); return time.Now().UTC() }
	_, e := s.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: common.Address{1}})
	if !errors.Is(e, context.Canceled) {
		t.Fatalf("expected canceled, got %v", e)
	}
	if len(s.walletChallenges) != 0 {
		t.Fatal("canceled challenge inserted")
	}
}

func TestIter1518InMemoryVerifyProofCanceledDoesNotConsume(t *testing.T) {
	s := NewInMemoryReadService(testConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	e := s.VerifyWalletProof(ctx, common.Address{1}, "absent", "invalid")
	if !errors.Is(e, context.Canceled) {
		t.Fatalf("expected canceled, got %v", e)
	}
}

func TestIter1519InMemoryCanceledDeadlinePreservesError(t *testing.T) {
	s := NewInMemoryReadService(testConfig())
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, e := s.CreateClaim(ctx, ClaimRequest{Address: common.Address{1}})
	if !errors.Is(e, context.DeadlineExceeded) {
		t.Fatalf("expected deadline, got %v", e)
	}
}
