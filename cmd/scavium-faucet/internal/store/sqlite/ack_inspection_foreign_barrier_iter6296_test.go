package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A foreign unresolved RPC window with the same hash is contradictory
// ownership evidence even while this claim is still sending. A window for
// a different hash is only a global fence and cannot be called ownership.
func TestAck6296PendingRejectsForeignRPCHashOwnership(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "foreign-rpc-ack.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 230)
	id := "pending-foreign-barrier-6296"
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 230, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); ok || e != nil {
		t.Fatalf("baseline pending: %v %v", ok, e)
	}
	for _, tc := range []struct{ name, value string }{
		{"text", hash.Hex()},
		{"blob", hash.Hex()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, e := s.db.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES (1,'other-claim-6296',?)`, tc.value); e != nil {
				t.Fatal(e)
			}
			if tc.name == "blob" {
				if _, e := s.db.ExecContext(ctx, `UPDATE broadcast_inflight SET tx_hash=CAST(tx_hash AS BLOB)`); e != nil {
					t.Fatal(e)
				}
			}
			ok, e := s.InspectDurableAck2749(ctx, id, hash)
			if _, e2 := s.db.ExecContext(ctx, `DELETE FROM broadcast_inflight`); e2 != nil {
				t.Fatal(e2)
			}
			if ok || e == nil {
				t.Fatalf("foreign RPC ownership accepted: %v %v", ok, e)
			}
		})
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES (1,'other-claim-6296','0x1111')`); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); ok || e != nil {
		t.Fatalf("unrelated pending RPC rejected: %v %v", ok, e)
	}
}
