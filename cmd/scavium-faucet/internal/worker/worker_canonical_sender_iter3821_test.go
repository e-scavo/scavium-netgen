package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A canonical-only worker must not requeue an ambiguous RPC outcome.
func TestWorker3821CanonicalOnlyGenericSendErrorStopsForReconciliation(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first-3821"), fakeClaim("second-3821")}}
	sender := &senderWithEvidence489{err: errors.New("unexpected upstream response")}
	audits := 0
	w := New(q, sender, DefaultConfig(), nil).WithCanonicalAudit2944(func(context.Context) error { audits++; return nil })
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "reconciliation") {
		t.Fatalf("expected reconciliation stop: %v", err)
	}
	if sender.calls != 1 || len(q.failed) != 0 || len(q.acked) != 0 || len(q.claims) != 1 || audits != 2 {
		t.Fatalf("unsafe canonical-only retry: sends=%d failed=%d acked=%d queued=%d audits=%d", sender.calls, len(q.failed), len(q.acked), len(q.claims), audits)
	}
}
