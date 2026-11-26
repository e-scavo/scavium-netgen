package worker

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

type inspectedLostAck2750 struct {
	*fakeQueue
	inspected  int
	verified   bool
	inspectErr error
}

func (q *inspectedLostAck2750) Ack(ctx context.Context, id string, tx domain.Transaction) error {
	if err := q.fakeQueue.Ack(ctx, id, tx); err != nil {
		return err
	}
	return errors.New("simulated lost ACK response")
}
func (q *inspectedLostAck2750) InspectDurableAck2749(_ context.Context, _ string, _ common.Hash) (bool, error) {
	q.inspected++
	return q.verified, q.inspectErr
}
func TestWorker2750LostAckReadbackStillFailsStop(t *testing.T) {
	for _, tc := range []struct {
		name       string
		verified   bool
		inspectErr error
		want       string
	}{
		{"verified", true, nil, "matching durable commit was verified"},
		{"unknown", false, nil, "simulated lost ACK response"},
		{"inspection-failed", false, errors.New("readback unavailable"), "durable ACK inspection inconclusive"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &inspectedLostAck2750{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first-2750"), fakeClaim("second-2750")}}, verified: tc.verified, inspectErr: tc.inspectErr}
			sender := &fakeSender{}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("missing outcome %q: %v", tc.want, err)
			}
			if sender.calls != 1 || q.inspected != 1 || len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("unsafe retry: sends=%d inspections=%d acked=%v failed=%v", sender.calls, q.inspected, q.acked, q.failed)
			}
		})
	}
}
