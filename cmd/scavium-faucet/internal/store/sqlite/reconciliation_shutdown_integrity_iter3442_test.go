package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter3442: a final callback can cancel its caller after all durable checks
// have passed. The operator must report cancellation and still release the
// exact owned lease, never turning the shutdown into a successful ACK.
func TestRenewing3442FinalCallbackCancellationReleasesFence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, receiptErr: ethereum.NotFound}
	called := false
	_, err := s.reconcileConfirmedSignedTransactionsRenewingWithCheck423(ctx, rpc, 3, "shutdown-3442", time.Second, 1, func(context.Context) error {
		called = true
		cancel()
		return nil
	})
	if !called {
		t.Fatal("final inspection callback was not invoked")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled callback was acknowledged: %v", err)
	}
	token, acquireErr := s.AcquireReconciliationFence(context.Background(), "after-shutdown-3442", time.Second)
	if acquireErr != nil {
		t.Fatalf("operator did not release its lease: %v", acquireErr)
	}
	if releaseErr := s.ReleaseReconciliationFence(context.Background(), *token); releaseErr != nil {
		t.Fatal(releaseErr)
	}
}
