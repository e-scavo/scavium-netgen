package worker

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A malformed adapter cannot prove that an economically invalid reservation
// is safe to release, even when no transaction is attached to its snapshot.
func TestWorker2652MalformedEconomicIdentityPreservesReservation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"zero_recipient", func(c *domain.Claim) { c.Address = common.Address{} }},
		{"missing_amount", func(c *domain.Claim) { c.AmountWei = nil }},
		{"negative_amount", func(c *domain.Claim) { c.AmountWei = big.NewInt(-1) }},
		{"unsupported_token", func(c *domain.Claim) { c.TokenType = "unknown" }},
		{"padded_claim_id_2657", func(c *domain.Claim) { c.ID = " ambiguous2652 " }},
	} {
		for _, withErr := range []bool{false, true} {
			t.Run(tc.name, func(t *testing.T) {
				bad := fakeClaim("ambiguous2652")
				tc.mutate(&bad)
				var adapterErr error
				if withErr {
					adapterErr = errors.New("adapter failed")
				}
				q := &signedMalformedQueue2636{claimsReturned: []domain.Claim{bad, fakeClaim("safe2652")}, err: adapterErr}
				sender := &fakeSender{}
				err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
				if err == nil || !strings.Contains(err.Error(), "reconciliation required") || len(q.released) != 1 || q.released[0] != "safe2652" || sender.calls != 0 {
					t.Fatalf("err=%v releases=%v sends=%d", err, q.released, sender.calls)
				}
			})
		}
	}
}

// Iter2653: cancellation is not proof that a malformed reservation is unsent.
// In particular the cleanup path must not release a zero-recipient snapshot.
func TestWorker2653CanceledInvalidRecipientPreservesLease(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	bad := fakeClaim("canceled-invalid2653")
	bad.Address = common.Address{}
	q := &cancelSignedQueue2637{signedMalformedQueue2636: signedMalformedQueue2636{claimsReturned: []domain.Claim{bad}}, cancel: cancel}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "reconciliation required") || len(q.released) != 0 || sender.calls != 0 {
		t.Fatalf("err=%v released=%v sends=%d", err, q.released, sender.calls)
	}
}
