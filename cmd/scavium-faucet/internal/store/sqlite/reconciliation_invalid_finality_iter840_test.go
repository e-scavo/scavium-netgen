package sqlite

import (
	"context"
	"math"
	"testing"
	"time"
)

// Every public recovery entrypoint must reject an unrepresentable threshold
// before opening an operator lease, persisting an observation or reading RPC.
func TestFencedRecovery840InvalidFinalityAcrossEntryPoints(t *testing.T) {
	s, claim, rpc := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	invalid := uint64(math.MaxInt64) + 1
	fence, err := s.AcquireReconciliationFence(ctx, "finality-840", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, invalid, *fence); err == nil {
		t.Fatal("observation accepted unrepresentable finality")
	}
	if _, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, invalid, *fence, 10); err == nil {
		t.Fatal("batch accepted unrepresentable finality")
	}
	if _, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, invalid, "once-840", time.Minute, 10); err == nil {
		t.Fatal("one-shot accepted unrepresentable finality")
	}
	if _, err := s.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, invalid, "renew-840", time.Second, 10); err == nil {
		t.Fatal("renewing accepted unrepresentable finality")
	}
	var observations, confirmations int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, claim).Scan(&observations); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil {
		t.Fatal(err)
	}
	if observations != 0 || confirmations != 0 || rpc.sends != 0 {
		t.Fatalf("invalid finality changed state: observations=%d confirmations=%d sends=%d", observations, confirmations, rpc.sends)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 3, *fence); err != nil {
		t.Fatalf("valid observation rejected: %v", err)
	}
}
