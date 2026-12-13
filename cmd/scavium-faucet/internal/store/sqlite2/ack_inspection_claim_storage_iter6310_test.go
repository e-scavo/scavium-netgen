package sqlite

import (
	"context"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Signed evidence must not certify a claim whose economic identity has
// become BLOB or numeric SQLite storage through an out-of-band edit.
func TestAck6310RejectsRequestIdentityPhysicalDrift(t *testing.T) {
	for _, tc := range []struct{ name, statement string }{
		{"address_blob", `UPDATE requests SET address=CAST(address AS BLOB) WHERE id=?`},
		{"amount_blob", `UPDATE requests SET amount_wei=CAST(amount_wei AS BLOB) WHERE id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack-identity.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 251)
			const claim = "claim6310"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, claim, hash, raw, 251, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.Ack(ctx, claim, domain.Transaction{Hash: hash}); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, claim, hash); !ok || e != nil {
				t.Fatalf("baseline: %v %v", ok, e)
			}
			if _, err = s.db.ExecContext(ctx, tc.statement, claim); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, claim, hash); ok || e == nil {
				t.Fatalf("tampered request accepted: %v %v", ok, e)
			}
		})
	}
}
