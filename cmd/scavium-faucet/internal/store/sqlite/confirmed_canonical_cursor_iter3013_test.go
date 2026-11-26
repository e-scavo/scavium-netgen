package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter3013: a checkpoint outside the proof inventory must not cause a false
// successful empty page or erase the cursor. The operator must see an error.
func TestCanonical3013DanglingCheckpointFailsClosed(t *testing.T) {
	s, _ := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.Exec(`CREATE TABLE canonical_audit_cursor_2942 (id INTEGER PRIMARY KEY CHECK(id=1), claim_id TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO canonical_audit_cursor_2942(id,claim_id) VALUES(1,'zzzz-dangling')`); err != nil {
		t.Fatal(err)
	}
	n, err := s.RunCanonicalAuditCycle2942(ctx, inconsistentHeaderRPC3010{}, 10)
	if err == nil || !strings.Contains(err.Error(), "missing confirmation") || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	var cursor string
	if err := s.db.QueryRow(`SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&cursor); err != nil {
		t.Fatal(err)
	}
	if cursor != "zzzz-dangling" {
		t.Fatalf("checkpoint changed: %q", cursor)
	}
}

// Iter3015: even a formerly valid checkpoint can become dangling after an
// external repair or damaged restore. Refuse to reset the cursor silently.
func TestCanonical3015DeletedCheckpointFailsClosed(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.Exec(`CREATE TABLE canonical_audit_cursor_2942 (id INTEGER PRIMARY KEY CHECK(id=1), claim_id TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO canonical_audit_cursor_2942(id,claim_id) VALUES(1,?)`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`DELETE FROM reconciliation_confirmations WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	n, err := s.RunCanonicalAuditCycle2942(ctx, inconsistentHeaderRPC3010{}, 10)
	if err == nil || !strings.Contains(err.Error(), "missing confirmation") || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	var after string
	if err := s.db.QueryRow(`SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != id {
		t.Fatalf("checkpoint was reset: %q != %q", after, id)
	}
}
