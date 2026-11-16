package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Iter451-453: public operator entrypoints must reject a nil context rather
// than panic, and must not consume a recovery fence or modify signed evidence.
func TestRecoveryNilContext453FailsClosed(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if evidence, err := s.InspectSendingRecoveryEvidence(nil); err == nil || evidence != nil || !strings.Contains(err.Error(), "requires context") {
		t.Fatalf("inspection: evidence=%v err=%v", evidence, err)
	}
	if count, err := s.UnresolvedSignedTransactionCount(nil); err == nil || count != 0 || !strings.Contains(err.Error(), "requires context") {
		t.Fatalf("count: %d err=%v", count, err)
	}
	cfg := ConfirmedRecoveryPreflightConfig422{}
	if err := s.ConfirmedRecoveryPreflight422(cfg)(nil); err == nil || !strings.Contains(err.Error(), "requires context") {
		t.Fatalf("callback: %v", err)
	}
	if _, err := s.ReconcileConfirmedSignedTransactionsRenewing348(nil, nil, 0, "", time.Second, 1); err == nil || !strings.Contains(err.Error(), "requires context") {
		t.Fatalf("renewing: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(context.Background(), `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("nil context modified reservation: %s", status)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "after-nil-context-453", time.Second)
	if err != nil {
		t.Fatalf("nil context leaked fence: %v", err)
	}
	if err := s.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
}
