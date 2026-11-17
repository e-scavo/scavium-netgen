package sqlite

import (
	"context"
	"math"
	"testing"
	"time"
)

// The lower-level read-only and legacy recovery APIs must share the same
// representable finality boundary as the fenced recovery entrypoints.
func TestFencedRecovery841InvalidFinalityAcrossLegacyAndReadOnly(t *testing.T) {
	s, claim, rpc := recoveryFixture817(t)
	defer s.Close()
	ctx := context.Background()
	invalid := uint64(math.MaxInt64) + 1
	if _, err := s.InspectUnresolvedSendingOnChain(ctx, rpc, claim, invalid); err == nil {
		t.Fatal("read-only sending inspection accepted unrepresentable finality")
	}
	if _, err := s.InspectUnresolvedSignedTransactions(ctx, rpc, invalid); err == nil {
		t.Fatal("read-only journal inspection accepted unrepresentable finality")
	}
	if _, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, invalid); err == nil {
		t.Fatal("legacy reconciliation accepted unrepresentable finality")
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
	fence, err := s.AcquireReconciliationFence(ctx, "finality-841", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 3, *fence); err != nil {
		t.Fatalf("valid finality failed after invalid requests: %v", err)
	}
}
