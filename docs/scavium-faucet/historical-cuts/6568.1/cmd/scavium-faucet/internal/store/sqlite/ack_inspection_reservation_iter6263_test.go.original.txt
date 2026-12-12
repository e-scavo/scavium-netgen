package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A v1 signed reservation binds the actual recipient and economic amount.
// A legacy v0 reservation deliberately has weaker historical semantics.
func TestAck6263InspectionRejectsVersionedReservationDrift(t *testing.T) {
	for _, tc := range []struct{ name, col, value string }{
		{"amount", "amount_wei", "17"},
		{"recipient", "address", "0x000000000000000000000000000000000000beef"},
		{"type", "token_type", "erc20"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "ack-reservation.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 208)
			id := "ack6263"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,token_address,status,created_at,updated_at,signed_payout_reservation_version)
       VALUES (?,'0x0000000000000000000000000000000000001234','1','native','','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, id); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 208, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
				t.Fatalf("valid versioned baseline: %v %v", ok, e)
			}
			// Simulate out-of-band mutation in a database where an operator had
			// removed the defensive triggers. This test is intentionally isolated.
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
			if _, e = s.db.ExecContext(ctx, `UPDATE requests SET `+tc.col+`=? WHERE id=?`, tc.value, id); e != nil {
				t.Fatalf("setup mutation: %v", e)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
				t.Fatalf("versioned %s drift accepted: %v %v", tc.name, ok, e)
			}
		})
	}
}

// Version-zero journal owners predate the economic binding introduced by v1.
// A readback cannot honestly infer the newer reservation contract.
func TestAck6263InspectionRetainsVersionZeroReservation(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "ack-v0.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 209)
	id := "ack6263-v0"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version)
 VALUES (?,'0x000000000000000000000000000000000000beef','99','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, id); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 209, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("legacy v0 rejected: %v %v", ok, e)
	}
}
