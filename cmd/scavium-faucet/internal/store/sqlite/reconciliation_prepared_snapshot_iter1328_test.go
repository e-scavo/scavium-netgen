package sqlite

import (
	"context"
	"testing"
	"time"
)

// A signed attempt's preparation timestamp is part of its immutable journal
// identity, even when its hash, sender, nonce and signed bytes remain unchanged.
func TestRecoverySnapshotRejectsPreparationTimeDrift1328(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	attempts, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 2)
	if err != nil || len(attempts) != 1 {
		t.Fatalf("list: count=%d err=%v", len(attempts), err)
	}
	a := attempts[0]
	if a.ClaimID != claim || a.PreparedAt.IsZero() {
		t.Fatal("missing immutable preparation timestamp")
	}
	if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
		t.Fatalf("valid snapshot: %v", err)
	}
	changed := a.PreparedAt.Add(time.Second).UTC().Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET prepared_at=? WHERE claim_id=?`, changed, claim); err == nil {
		t.Fatal("immutable journal accepted preparation timestamp mutation")
	}
	if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
		t.Fatalf("rejected mutation changed recovery snapshot: %v", err)
	}
}
