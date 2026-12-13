package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A valid signed journal does not attest altered claim lifecycle timestamps.
// Readback must refuse impossible, non-TEXT or future timestamps rather than
// interpreting a damaged claim as a durable lost-response ACK.
func TestAck6287ClaimChronologyPhysicalDrift(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"created_blob", `UPDATE requests SET created_at=CAST(created_at AS BLOB) WHERE id=?`},
		{"updated_blob", `UPDATE requests SET updated_at=CAST(updated_at AS BLOB) WHERE id=?`},
		{"malformed_created", `UPDATE requests SET created_at='not-a-date' WHERE id=?`},
		{"malformed_updated", `UPDATE requests SET updated_at='not-a-date' WHERE id=?`},
		{"inverted", `UPDATE requests SET created_at='2026-02-01T00:00:00Z',updated_at='2026-01-01T00:00:00Z' WHERE id=?`},
		{"future_created", `UPDATE requests SET created_at='2999-01-01T00:00:00Z',updated_at='2999-01-02T00:00:00Z' WHERE id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "claim-time.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 252)
			const claim = "claim6287"
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err := s.PrepareSignedTransaction(ctx, claim, hash, raw, 252, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, claim, domain.Transaction{Hash: hash}); err != nil {
				t.Fatal(err)
			}
			if ok, err := s.InspectDurableAck2749(ctx, claim, hash); err != nil || !ok {
				t.Fatalf("baseline %v %v", ok, err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation, claim); err != nil {
				t.Fatal(err)
			}
			if ok, err := s.InspectDurableAck2749(ctx, claim, hash); err == nil || ok {
				t.Fatalf("altered claim chronology accepted: ok=%v err=%v", ok, err)
			}
		})
	}
}
