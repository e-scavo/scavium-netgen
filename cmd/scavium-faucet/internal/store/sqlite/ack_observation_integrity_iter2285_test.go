package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

// Iter2285: a transaction INSERT trigger must not mutate reconciliation RPC
// evidence, even when the affected observation belongs to another claim.
func TestAck2285RejectsObservationTamper(t *testing.T) {
	for _, tc := range []struct{ name, stmt string }{
		{"owner", "UPDATE reconciliation_observations SET fence_owner='forged' WHERE claim_id='ack2285-sibling'"},
		{"nul", "UPDATE reconciliation_observations SET fence_owner=fence_owner||char(0)||'hidden' WHERE claim_id='ack2285-sibling'"},
		{"type", "UPDATE reconciliation_observations SET fence_owner=CAST(fence_owner AS BLOB) WHERE claim_id='ack2285-sibling'"},
		{"delete", "DELETE FROM reconciliation_observations WHERE claim_id='ack2285-sibling'"},
		{"insert", "INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) SELECT claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at FROM reconciliation_observations WHERE claim_id='ack2285-sibling'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"ack2285-current", "ack2285-sibling"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES ('ack2285-sibling','0x1234',1,'owner',0,0,0,'2026-01-01T00:00:00Z')`); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 12)
			if err := s.PrepareSignedTransaction(ctx, "ack2285-current", hash, signed, 12, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2285_corrupt AFTER INSERT ON transactions BEGIN `+tc.stmt+`; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, "ack2285-current", domain.Transaction{Hash: hash}); err == nil {
				t.Fatal("Ack accepted altered observation evidence")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id='ack2285-sibling' AND fence_owner='owner'`).Scan(&count); err != nil || count != 1 {
				t.Fatalf("rollback observation count=%d err=%v", count, err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='ack2285-current'`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("rollback transaction count=%d err=%v", count, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2285_corrupt`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, "ack2285-current", domain.Transaction{Hash: hash}); err != nil {
				t.Fatalf("legitimate retry: %v", err)
			}
		})
	}
}
