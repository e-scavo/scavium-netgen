package sqlite

import (
	"context"
	"testing"
)

func TestRecoverySnapshot5228OrphanJournal(t *testing.T) {
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	attempts, err := s.ListUnresolvedSignedAttempts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
		t.Fatal(err)
	}
	// Simulate historical corruption by removing request transition guards.
	rows, err := s.db.Query(`SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='requests'`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		t.Fatal(err)
	}
	rows.Close()
	for _, name := range names {
		if _, err = s.db.Exec(`DROP TRIGGER "` + name + `"`); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.db.Exec(`UPDATE requests SET status='queued' WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.validateExclusiveRecoverySnapshot336(ctx, nil); err == nil {
		t.Fatal("accepted orphan unresolved journal")
	}
}
