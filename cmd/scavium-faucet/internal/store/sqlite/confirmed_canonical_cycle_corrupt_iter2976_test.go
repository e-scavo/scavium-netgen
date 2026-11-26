package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2976: a corrupted durable identity must not be interpreted as an
// exhausted page; no cursor or alert may be committed by the operator cycle.
func TestCanonicalCycle2976CorruptIdentityDoesNotAdvanceCursor(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_confirmations SET claim_id='' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	count, err := s.RunCanonicalAuditCycle2942(ctx, auditRPC2937{}, 10)
	if count != 0 || err == nil || !strings.Contains(err.Error(), "empty durable claim ID") {
		t.Fatalf("count=%d err=%v", count, err)
	}
	var cursorCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM canonical_audit_cursor_2942`).Scan(&cursorCount); err != nil {
		t.Fatal(err)
	}
	if cursorCount != 0 {
		t.Fatalf("cursor unexpectedly advanced: %d", cursorCount)
	}
}
