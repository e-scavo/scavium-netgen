package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A malformed adapter may label an ERC20 reservation as native. Neither an
// adapter error nor a broken single-reservation contract proves the lease is
// unsent; reopening it would permit another payout while the journal is
// ambiguous. Independent well-formed claims may still be released.
func TestWorker2654NativeReservationWithERC20MetadataNeverReleased(t *testing.T) {
	variants := []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"contract_address", func(c *domain.Claim) {
			c.TokenAddress = common.HexToAddress("0x1234567890123456789012345678901234567890")
		}},
		{"token_id", func(c *domain.Claim) { c.TokenID = "42" }},
		{"decimals", func(c *domain.Claim) { c.TokenDecimals = 18 }},
	}
	for _, v := range variants {
		for _, withError := range []bool{false, true} {
			t.Run(v.name+map[bool]string{false: "_batch", true: "_error"}[withError], func(t *testing.T) {
				bad := fakeClaim("ambiguous-2654")
				bad.TokenType = domain.TokenTypeNative
				v.mutate(&bad)
				good := fakeClaim("safe-2654")
				q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad, good}}
				if withError {
					q.err = errors.New("adapter failed")
				}
				sender := &fakeSender{}
				err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
				if err == nil || !strings.Contains(err.Error(), "reconciliation required") {
					t.Fatalf("expected reconciliation, got %v", err)
				}
				for _, id := range q.released {
					if id == bad.ID {
						t.Fatalf("released ambiguous native reservation: %v", q.released)
					}
				}
				if sender.calls != 0 || len(q.acked) != 0 {
					t.Fatalf("unexpected send or ACK: %d %v", sender.calls, q.acked)
				}
			})
		}
	}
}

// Iter2655: the same ambiguous native reservation must also be refused on
// the ordinary one-claim path, before the external sender can broadcast it.
func TestWorker2655NativeReservationWithERC20MetadataCannotBroadcast(t *testing.T) {
	for _, mutate := range []func(*domain.Claim){
		func(c *domain.Claim) {
			c.TokenAddress = common.HexToAddress("0x1234567890123456789012345678901234567890")
		},
		func(c *domain.Claim) { c.TokenID = "42" },
		func(c *domain.Claim) { c.TokenDecimals = 18 },
	} {
		claim := fakeClaim("native-2655")
		claim.TokenType = domain.TokenTypeNative
		mutate(&claim)
		q := &fakeQueue{claims: []domain.Claim{claim}}
		sender := &fakeSender{}
		err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil || !strings.Contains(err.Error(), "unsafe reserved payout") {
			t.Fatalf("expected rejection, got %v", err)
		}
		if sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 {
			t.Fatalf("unexpected transition: send=%d ack=%v fail=%v", sender.calls, q.acked, q.failed)
		}
	}
}

// Iter2656: cancellation after an ambiguous native reservation must not
// release it, even though no signed transaction has been attached yet.
func TestWorker2656CanceledAmbiguousNativeReservationPreservesLease(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	claim := fakeClaim("native-cancel-2656")
	claim.TokenType = domain.TokenTypeNative
	claim.TokenAddress = common.HexToAddress("0x1234567890123456789012345678901234567890")
	q := &cancelSignedQueue2637{signedMalformedQueue2636: signedMalformedQueue2636{claimsReturned: []domain.Claim{claim}}, cancel: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "reconciliation required") {
		t.Fatalf("expected cancellation and reconciliation, got %v", err)
	}
	if len(q.released) != 0 || sender.calls != 0 || len(q.acked) != 0 {
		t.Fatalf("unsafe release/send/ack: %v %d %v", q.released, sender.calls, q.acked)
	}
}
