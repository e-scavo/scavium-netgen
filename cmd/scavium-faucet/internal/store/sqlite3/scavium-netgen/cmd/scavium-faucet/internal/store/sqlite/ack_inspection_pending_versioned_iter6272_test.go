package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Even before Ack is written, the inspector must not return an innocuous
// "still pending" result if a versioned signed reservation was tampered with.
func TestAck6272PendingVersionedReservationFailClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack-pending-v1.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := "ack6272-pending-v1"
	hash, raw, sender := signedFixture93(t, 222)
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,token_address,status,created_at,updated_at,signed_payout_reservation_version)
 VALUES (?,'0x0000000000000000000000000000000000001234','1','native','','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 222, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || ok {
		t.Fatalf("valid pending state: %v %v", ok, e)
	}
	rows, e := s.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='requests'`)
	if e != nil {
		t.Fatal(e)
	}
	var names []string
	for rows.Next() {
		var name string
		if e = rows.Scan(&name); e != nil {
			t.Fatal(e)
		}
		names = append(names, name)
	}
	if e = rows.Err(); e != nil {
		t.Fatal(e)
	}
	rows.Close()
	for _, name := range names {
		if _, e = s.db.ExecContext(ctx, `DROP TRIGGER "`+name+`"`); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = s.db.ExecContext(ctx, `UPDATE requests SET amount_wei='19' WHERE id=?`, id); e != nil {
		t.Fatal(e)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
		t.Fatalf("tampered pending reservation classified as ordinary pending: %v %v", ok, e)
	}
}
