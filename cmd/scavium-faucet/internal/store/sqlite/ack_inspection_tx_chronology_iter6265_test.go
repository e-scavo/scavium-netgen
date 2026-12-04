package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAck6265InspectionRejectsTransactionChronologyDrift(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"created_blob", `UPDATE transactions SET created_at=CAST(created_at AS BLOB) WHERE request_id=?`},
		{"updated_blob", `UPDATE transactions SET updated_at=CAST(updated_at AS BLOB) WHERE request_id=?`},
		{"bad_created", `UPDATE transactions SET created_at='not-a-timestamp' WHERE request_id=?`},
		{"future_updated", `UPDATE transactions SET updated_at='2999-01-01T00:00:00Z' WHERE request_id=?`},
		{"inverted", `UPDATE transactions SET created_at='2026-01-02T00:00:00Z',updated_at='2026-01-01T00:00:00Z' WHERE request_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "ack-time.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 210)
			id := "ack6265"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 210, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
				t.Fatalf("valid baseline: %v %v", ok, e)
			}
			if _, err = s.db.ExecContext(ctx, tc.mutation, id); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
				t.Fatalf("drift %s accepted: %v %v", tc.name, ok, e)
			}
		})
	}
}
