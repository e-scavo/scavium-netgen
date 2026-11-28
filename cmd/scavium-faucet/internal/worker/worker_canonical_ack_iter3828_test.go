package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type ackFailureQueue3828 struct {
	*fakeQueue
	ackCalls int
}

func (q *ackFailureQueue3828) Ack(_ context.Context, _ string, _ domain.Transaction) error {
	q.ackCalls++
	return errors.New("commit outcome unknown")
}

// A successful broadcast followed by an ambiguous ACK must stop the batch.
// A canonical audit cannot turn a lost commit response into retry authority.
func TestWorker3828CanonicalOnlyLostACKStopsBeforeSecondBroadcast(t *testing.T) {
	q := &ackFailureQueue3828{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first-3828"), fakeClaim("second-3828")}}}
	sender := &senderWithEvidence489{tx: domain.Transaction{Hash: common.HexToHash("0x3828")}}
	audits := 0
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error { audits++; return nil })
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "commit outcome unknown") {
		t.Fatalf("lost ACK not reported: %v", err)
	}
	if sender.calls != 1 || q.ackCalls != 1 || len(q.failed) != 0 || len(q.acked) != 0 || len(q.claims) != 1 || audits != 2 {
		t.Fatalf("unsafe lost-ACK handling: sends=%d ackCalls=%d failed=%d acked=%d queued=%d audits=%d", sender.calls, q.ackCalls, len(q.failed), len(q.acked), len(q.claims), audits)
	}
}
