package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
)

// A cursor write failure must undo the alert in the SAME transaction.
func TestCanonicalCycle2943CursorFailureRollsBackAlerts(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_audit_cursor_2942(id INTEGER PRIMARY KEY CHECK(id=1), claim_id TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_canonical_cursor_2943 BEFORE UPDATE ON canonical_audit_cursor_2942 BEGIN SELECT RAISE(ABORT,'cursor write rejected'); END`); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RunCanonicalAuditCycle2942(ctx, auditRPC2937{err: ethereum.NotFound}, 1); err == nil || n != 0 {
		t.Fatalf("expected atomic rejection n=%d err=%v", n, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM canonical_confirmation_alerts_2940`).Scan(&count); err == nil && count != 0 {
		t.Fatalf("alert survived cursor failure: %d", count)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_canonical_cursor_2943`); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RunCanonicalAuditCycle2942(ctx, auditRPC2937{err: ethereum.NotFound}, 1); err != nil || n != 1 {
		t.Fatalf("retry n=%d err=%v", n, err)
	}
	var cursor string
	if err := s.db.QueryRowContext(ctx, `SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&cursor); err != nil || cursor != id {
		t.Fatalf("cursor %q %v", cursor, err)
	}
	alerts, err := s.ListCanonicalAlerts2940(ctx, "", 10)
	if err != nil || len(alerts) != 1 || alerts[0].Observations != 1 {
		t.Fatalf("alerts %+v %v", alerts, err)
	}
}
