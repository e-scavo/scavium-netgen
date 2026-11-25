package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A failed renewal must interrupt an in-flight receipt RPC rather than wait
// for its normal completion. Closing the SQLite handle simulates permanent
// renewal failure; the test deliberately does not assert cleanup success,
// since the closed handle cannot release its durable lease.
type receiptWaitForCancel2544 struct {
	*reconciliationRPC86
	entered  chan struct{}
	canceled chan struct{}
}

func (c *receiptWaitForCancel2544) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	close(c.entered)
	<-ctx.Done()
	close(c.canceled)
	return nil, ctx.Err()
}
func TestRenewingBatch2544HeartbeatFailureCancelsBlockedRPC(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	rpc := &receiptWaitForCancel2544{
		reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 102},
		entered:             make(chan struct{}), canceled: make(chan struct{}),
	}
	done := make(chan error, 1)
	go func() {
		_, err := s.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), rpc, 3, "heartbeat-2544", 600*time.Millisecond, 1)
		done <- err
	}()
	select {
	case <-rpc.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("receipt RPC did not start")
	}
	if err := s.db.Close(); err != nil {
		t.Fatalf("close sqlite: %v", err)
	}
	select {
	case <-rpc.canceled:
	case <-time.After(3 * time.Second):
		t.Fatal("failed renewal did not cancel blocked RPC")
	}
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "renew reconciliation fence") {
			t.Fatalf("expected renewal failure, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("operator did not return after failed heartbeat")
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected broadcast")
	}
}
