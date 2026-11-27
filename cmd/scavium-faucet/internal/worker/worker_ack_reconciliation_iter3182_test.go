package worker

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3182: a lost ACK response after a successful durable write must
// stop the running worker, not merely the current poll. A second poll could
// reserve another payout while the previous outcome remains ambiguous.
func TestWorker3182LostAckStopsRunBeforeNextPayout(t *testing.T) {
	for _, tc := range []struct {
		name          string
		verified      bool
		inspectionErr error
	}{
		{"durable-commit-visible", true, nil},
		{"durable-commit-unverified", false, nil},
		{"readback-failed", false, errors.New("readback failed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &inspectedLostAck2750{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first-3182"), fakeClaim("second-3182")}}, verified: tc.verified, inspectErr: tc.inspectionErr}
			sender := &fakeSender{}
			cfg := DefaultConfig()
			cfg.PollInterval = time.Millisecond
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			err := New(q, sender, cfg, nil).Run(ctx)
			if err == nil || !strings.Contains(err.Error(), "persist acknowledgement") {
				t.Fatalf("expected fatal ACK ambiguity: %v", err)
			}
			if sender.calls != 1 || q.inspected != 1 || len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("unexpected second send: calls=%d inspections=%d ack=%v fail=%v", sender.calls, q.inspected, q.acked, q.failed)
			}
		})
	}
}

// Impl26/3183: ACK inspection must use the actual sender hash and durable
// claim identity. An inspection adapter must not be asked to reconcile a
// different claim/hash pair after a successful broadcast.
type strictAckInspection3183 struct {
	*inspectedLostAck2750
	inspectedID   string
	inspectedHash common.Hash
}

func (q *strictAckInspection3183) InspectDurableAck2749(ctx context.Context, id string, hash common.Hash) (bool, error) {
	q.inspectedID = id
	q.inspectedHash = hash
	return q.inspectedLostAck2750.InspectDurableAck2749(ctx, id, hash)
}
func TestWorker3183LostAckInspectionBindsClaimAndHash(t *testing.T) {
	q := &strictAckInspection3183{inspectedLostAck2750: &inspectedLostAck2750{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("bind-3183")}}, verified: true}}
	sender := &fakeSender{}
	err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || q.inspectedID != "bind-3183" || q.inspectedHash != common.BigToHash(big.NewInt(1)) || sender.calls != 1 || len(q.failed) != 0 {
		t.Fatalf("ACK readback not bound: err=%v id=%q hash=%s calls=%d", err, q.inspectedID, q.inspectedHash, sender.calls)
	}
}
