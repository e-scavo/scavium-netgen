package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestBroadcast2921ExtraMarkerTriggerRollsBack(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "extra.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 61)
	id := "extra-2921"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 61, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER extra_marker_2921 AFTER INSERT ON broadcast_inflight BEGIN INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(2,NEW.claim_id,NEW.tx_hash); END`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
		t.Fatalf("unexpected begin result: %v", err)
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("marker rollback: %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER extra_marker_2921`); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}

func TestBroadcast2922JournalChangedByDeleteTriggerRollsBack(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "journal.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if s.broadcastLock != nil {
			s.releaseBroadcastProcessLock()
		}
		_ = s.Close()
	}()
	hash, raw, sender := signedFixture93(t, 62)
	id := "journal-2922"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 62, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER change_journal_2922 AFTER DELETE ON broadcast_inflight BEGIN UPDATE requests SET status='confirmed' WHERE id=OLD.claim_id; END`); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err == nil || !strings.Contains(err.Error(), "ownership changed during release") {
		t.Fatalf("unexpected end result: %v", err)
	}
	var n int
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("marker lost: %d %v", n, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("journal rollback: %s %v", status, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER change_journal_2922`); err != nil {
		t.Fatal(err)
	}
	if err = s.EndSignedBroadcast(ctx, id, hash); err != nil {
		t.Fatal(err)
	}
}
