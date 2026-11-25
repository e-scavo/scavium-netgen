package worker

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

type duplicateHashSender2505 struct{}

func (duplicateHashSender2505) Send(context.Context, domain.Claim) (domain.Transaction, error) {
	return domain.Transaction{Hash: common.HexToHash("0x2505")}, nil
}

func TestWorker2505DuplicateTransactionHashStopsBeforeSecondAck(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("first2505"), fakeClaim("second2505")}}
	w := New(q, duplicateHashSender2505{}, DefaultConfig(), nil)
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "reused transaction hash") {
		t.Fatalf("expected duplicate hash fence, got %v", err)
	}
	if len(q.acked) != 1 || q.acked[0] != "first2505" || len(q.failed) != 0 {
		t.Fatalf("unsafe state: acked=%v failed=%v", q.acked, q.failed)
	}
}
