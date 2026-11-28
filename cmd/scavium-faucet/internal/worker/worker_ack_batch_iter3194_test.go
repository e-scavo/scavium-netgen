package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Impl26/3194: the first durable ACK in a batch does not authorize later
// payouts after a second ACK loses its response. A third queued claim must
// remain untouched even if readback verifies the second commit.
type secondLostAck3194 struct {
	*fakeQueue
	acks      int
	inspected int
	verified  bool
}

func (q *secondLostAck3194) Ack(ctx context.Context, id string, tx domain.Transaction) error {
	q.acks++
	if err := q.fakeQueue.Ack(ctx, id, tx); err != nil {
		return err
	}
	if q.acks == 2 {
		return errors.New("lost second ACK response")
	}
	return nil
}
func (q *secondLostAck3194) InspectDurableAck2749(_ context.Context, _ string, _ common.Hash) (bool, error) {
	q.inspected++
	if q.acks == 1 {
		return true, nil
	}
	return q.verified, nil
}
func TestWorker3194SecondAckAmbiguityStopsRemainingBatch(t *testing.T) {
	for _, verified := range []bool{false, true} {
		q := &secondLostAck3194{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first-3194"), fakeClaim("second-3194"), fakeClaim("third-3194")}}, verified: verified}
		s := &fakeSender{}
		err := New(q, s, DefaultConfig(), nil).processBatch(context.Background())
		if err == nil || !strings.Contains(err.Error(), "lost second ACK response") {
			t.Fatalf("verified=%v err=%v", verified, err)
		}
		if s.calls != 2 || q.acks != 2 || q.inspected != 2 || len(q.acked) != 2 || len(q.failed) != 0 || len(q.claims) != 1 || q.claims[0].ID != "third-3194" {
			t.Fatalf("verified=%v sends=%d acks=%d inspections=%d durable=%v failed=%v remaining=%v", verified, s.calls, q.acks, q.inspected, q.acked, q.failed, q.claims)
		}
	}
}
