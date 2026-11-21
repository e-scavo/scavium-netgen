package chain

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter700: a canonical receipt with fewer confirmations is evidence of mining,
// not a reason to abort inspection or to authorize a retry.
func TestRecovery702CanonicalPendingDepth(t *testing.T) {
	c, raw, hash := recoveryClient699(t)
	c.blockNumber = 100
	c.secondHead = 100
	out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 3)
	if err != nil || !out.ReceiptFound || out.Confirmed || out.Reverted || out.Confirmations != 1 {
		t.Fatalf("pending canonical evidence: %+v, %v", out, err)
	}
	if c.receiptCalls != 2 || c.headerCalls != 3 || c.headCalls != 2 {
		t.Fatalf("canonical evidence was not rechecked: %d/%d/%d", c.receiptCalls, c.headerCalls, c.headCalls)
	}
}

// Iter701: the second RPC observation cannot silently change the legacy
// post-execution state root even if all other receipt fields match.
func TestRecovery702PostStateMutation(t *testing.T) {
	c, raw, hash := recoveryClient699(t)
	c.receipt.PostState = []byte{1, 2, 3}
	c.secondReceipt = c.receipt
	c.mutateSecond = func(r *types.Receipt) { r.PostState[0] = 9 }
	out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2)
	if err == nil || !strings.Contains(err.Error(), "changed") || out.Confirmed || out.Reverted {
		t.Fatalf("accepted mutable post-state evidence: %+v, %v", out, err)
	}
}

type canceledJournal702 struct {
	cancel context.CancelFunc
	called bool
}

func (s *canceledJournal702) ListUnresolvedSignedAttempts(context.Context) ([]DurableAttemptRecord, error) {
	s.called = true
	s.cancel()
	return []DurableAttemptRecord{{ClaimID: "must-not-process"}}, nil
}
func TestRecovery702JournalCancellationAfterRead(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	source := &canceledJournal702{cancel: cancel}
	reports, err := InspectJournal(ctx, source, nil, 2)
	if !source.called || !errors.Is(err, context.Canceled) || len(reports) != 0 {
		t.Fatalf("stale journal snapshot processed: %+v %v", reports, err)
	}
}
func TestRecovery702JournalRejectsNilContext(t *testing.T) {
	reports, err := InspectJournal(nil, &canceledJournal702{}, nil, 2)
	if err == nil || len(reports) != 0 {
		t.Fatalf("nil context accepted: %+v %v", reports, err)
	}
}
