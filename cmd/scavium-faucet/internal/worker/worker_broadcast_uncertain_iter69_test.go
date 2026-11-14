package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestBroadcastUncertainStopsBatchWithoutRetry(t *testing.T) {
	q := &fakeQueue{claims: []domain.Claim{fakeClaim("ambiguous"), fakeClaim("untouched")}}
	s := &fakeSender{err: &chain.BroadcastUncertainError{Hash: common.HexToHash("0x01"), Cause: errors.New("rpc timeout")}}
	w := New(q, s, DefaultConfig(), nil)
	err := w.processBatch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "reconciliation") {
		t.Fatalf("expected reconciliation error, got %v", err)
	}
	if s.calls != 1 || len(q.failed) != 0 || len(q.acked) != 0 {
		t.Fatalf("unsafe retry/ack: sends=%d fail=%d ack=%d", s.calls, len(q.failed), len(q.acked))
	}
	if len(q.claims) != 1 || q.claims[0].ID != "untouched" {
		t.Fatalf("next claim should remain untouched: %+v", q.claims)
	}
}
