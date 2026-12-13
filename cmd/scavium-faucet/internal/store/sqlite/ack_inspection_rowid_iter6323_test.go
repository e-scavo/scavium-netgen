package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A transaction row whose INTEGER PRIMARY KEY was moved to a nonpositive ID
// is not evidence inserted by the normal AUTOINCREMENT writer, even if its
// hash and signed RLP journal still match.
func TestAck6323RejectsUnreachableReceiptRowIDs(t *testing.T) {
	for _, badID := range []int64{0, -17} {
		t.Run(map[bool]string{true: "zero", false: "negative"}[badID == 0], func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack-rowid.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, signed, sender := signedFixture93(t, 235)
			const claim = "claim6323"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err := s.PrepareSignedTransaction(ctx, claim, hash, signed, 235, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, claim, domain.Transaction{Hash: hash}); err != nil {
				t.Fatal(err)
			}
			if yes, err := s.InspectDurableAck2749(ctx, claim, hash); !yes || err != nil {
				t.Fatalf("baseline: %v %v", yes, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE transactions SET id=? WHERE request_id=?`, badID, claim); err != nil {
				t.Fatal(err)
			}
			if yes, err := s.InspectDurableAck2749(ctx, claim, hash); yes || err == nil {
				t.Fatalf("accepted ID %d: %v %v", badID, yes, err)
			}
		})
	}
}
