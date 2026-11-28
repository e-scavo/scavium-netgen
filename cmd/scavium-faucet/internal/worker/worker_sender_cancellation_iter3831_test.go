package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type cancelOnSuccessfulSend3831 struct {
	cancel context.CancelFunc
	tx     domain.Transaction
	calls  int
}

func (s *cancelOnSuccessfulSend3831) Send(context.Context, domain.Claim) (domain.Transaction, error) {
	s.calls++
	s.cancel()
	return s.tx, nil
}

// A sender may cancel the parent after broadcasting but before returning.
// Malformed post-broadcast evidence must preserve both the safety failure
// and the shutdown cause, without ACK, Fail or a second Send.
func TestWorker3831CanceledMalformedSenderEvidencePreservesBothCauses(t *testing.T) {
	for _, tc := range []struct {
		name       string
		tx         domain.Transaction
		diagnostic string
	}{
		{"hashless", domain.Transaction{}, "without a transaction hash"},
		{"contradictory-status", domain.Transaction{Hash: common.HexToHash("0x3831"), Status: domain.ClaimStatusFailed}, "evidence mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			q := &fakeQueue{claims: []domain.Claim{fakeClaim("first3831"), fakeClaim("second3831")}}
			sender := &cancelOnSuccessfulSend3831{cancel: cancel, tx: tc.tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(ctx)
			if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("lost shutdown or reconciliation cause: %v", err)
			}
			if sender.calls != 1 || len(q.acked) != 0 || len(q.failed) != 0 || len(q.claims) != 1 {
				t.Fatalf("unsafe continuation: sends=%d ack=%d fail=%d queued=%d", sender.calls, len(q.acked), len(q.failed), len(q.claims))
			}
		})
	}
}
