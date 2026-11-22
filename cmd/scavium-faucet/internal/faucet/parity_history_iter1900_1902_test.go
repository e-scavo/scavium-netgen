package faucet

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1900: the nil-store fast path must preserve cancellation semantics.
func TestParity1900PersistentNilHistoryCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := &PersistentReadService{}
	_, err := svc.AddressHistory(ctx, common.Address{}, 1, 0)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled history, got %v", err)
	}
}

// Iter1902: even a canceled lookup must not report a successful claim.
func TestParity1902PersistentGetClaimCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := &PersistentReadService{}
	_, found, err := svc.GetClaim(ctx, "any")
	if found || !errors.Is(err, context.Canceled) {
		t.Fatalf("found=%v err=%v", found, err)
	}
}
