package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type negativeReadback3837 struct {
	*fakeQueue
	inspected int
}

func (q *negativeReadback3837) Ack(context.Context, string, domain.Transaction) error {
	return errors.New("commit response unavailable")
}
func (q *negativeReadback3837) InspectDurableAck2749(context.Context, string, common.Hash) (bool, error) {
	q.inspected++
	return false, nil
}

func TestWorker3837NegativeAckReadbackDoesNotAuthorizeRetry(t *testing.T) {
	q := &negativeReadback3837{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first3837"), fakeClaim("second3837")}}}
	s := &evidenceSender2557{result: domain.Transaction{Hash: common.HexToHash("0x3837")}}
	err := New(q, s, DefaultConfig(), nil).processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "matching durable commit was not observed") || !strings.Contains(err.Error(), "commit response unavailable") {
		t.Fatalf("missing ambiguity diagnostic: %v", err)
	}
	if q.inspected != 1 || s.calls != 1 || len(q.acked) != 0 || len(q.failed) != 0 || len(q.claims) != 1 {
		t.Fatalf("unsafe continuation: inspected=%d sends=%d ack=%v fail=%v remaining=%v", q.inspected, s.calls, q.acked, q.failed, q.claims)
	}
}

type cancelingNegativeReadback3838 struct {
	*negativeReadback3837
	cancel context.CancelFunc
}

func (q *cancelingNegativeReadback3838) InspectDurableAck2749(ctx context.Context, id string, h common.Hash) (bool, error) {
	q.cancel()
	return q.negativeReadback3837.InspectDurableAck2749(ctx, id, h)
}

func TestWorker3838NegativeReadbackPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	q := &cancelingNegativeReadback3838{negativeReadback3837: &negativeReadback3837{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first3838"), fakeClaim("second3838")}}}, cancel: cancel}
	s := &evidenceSender2557{result: domain.Transaction{Hash: common.HexToHash("0x3838")}}
	err := New(q, s, DefaultConfig(), nil).processBatch(ctx)
	if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "matching durable commit was not observed") {
		t.Fatalf("lost shutdown or ambiguous ACK: %v", err)
	}
	if s.calls != 1 || q.inspected != 1 || len(q.failed) != 0 || len(q.acked) != 0 {
		t.Fatalf("unsafe continuation: sends=%d inspections=%d", s.calls, q.inspected)
	}
}
