package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

func TestAck2755PendingClaimRejectsForeignHashOwnership(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack2755.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 85)
	for _, id := range []string{"ack2755-owner", "ack2755-pending"} {
		if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.PrepareSignedTransaction(ctx, "ack2755-pending", hash, raw, 85, sender, 31337); err != nil {
		t.Fatal(err)
	}
	// Simulate a conflicting legacy row: the other claim already owns this hash.
	if _, err = s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,?,?,?,'1','sent','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "ack2755-owner", hash.Hex(), sender.Hex(), sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, "ack2755-pending", hash); e == nil || ok {
		t.Fatalf("foreign hash accepted: %v %v", ok, e)
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM transactions WHERE request_id='ack2755-owner'`); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, "ack2755-pending", hash); e != nil || ok {
		t.Fatalf("restored pending claim: %v %v", ok, e)
	}
}
