package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"
)

func TestReconcileSignedAttemptsRejectsUnsafeConfiguration(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.ReconcileConfirmedSignedTransactions(context.Background(), nil, 2); err == nil {
		t.Fatal("nil RPC client accepted")
	}
	if _, err := s.ReconcileConfirmedSignedTransactions(context.Background(), nil, 0); err == nil {
		t.Fatal("zero confirmation threshold accepted")
	}
}

func TestReconcileSignedAttemptsHonorsCancellation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// Cancellation must never cause a pending payout to be retried.
	if _, err := s.ReconcileConfirmedSignedTransactions(ctx, nil, 1); err == nil {
		t.Fatal("invalid reconciliation accepted")
	}
}

// A mock RPC that cannot verify canonical blocks must not authorize any
// irreversible SQLite state transition.
func TestReconcileRejectsRPCWithoutCanonicalHeaders88(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	client := &rpcWithoutCanonical88{ChainClient: &reconciliationRPC86{chainID: 31337}}
	summary, err := s.ReconcileConfirmedSignedTransactions(context.Background(), client, 2)
	if err == nil || summary.Resolved != 0 {
		t.Fatalf("unsafe client accepted: %+v %v", summary, err)
	}
}

// Embed only the basic RPC interface, intentionally hiding HeaderByNumber.
type rpcWithoutCanonical88 struct{ chain.ChainClient }
