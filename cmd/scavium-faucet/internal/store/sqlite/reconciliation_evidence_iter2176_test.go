package sqlite

import (
	"context"
	"testing"
)

// Iter2176: a malformed recorded observation must fail before accessing live
// authority, even with a non-nil RPC client and a valid SQLite handle.
func TestRecordedConfirmation2176DetachedEvidenceSkipsAuthorityCallback(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	calls := 0
	rpc := &reconciliationRPC86{}
	err := s.resolveRecordedConfirmedInspectionWithToken2173(context.Background(), rpc, id, 3, func() ReconciliationFence { calls++; return ReconciliationFence{} }, &SendingRPCInspection{ClaimID: id}, 1)
	if err == nil {
		t.Fatal("detached evidence accepted")
	}
	if calls != 0 {
		t.Fatalf("authority provider called %d times for detached evidence", calls)
	}
	assertPendingWithoutProof320(t, s, id)
}
