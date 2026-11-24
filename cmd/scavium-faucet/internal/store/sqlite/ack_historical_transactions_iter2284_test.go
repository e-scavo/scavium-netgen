package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestAck2284RejectsHistoricalTransactionTamper(t *testing.T) {
	for _, tc := range []struct{ name, stmt string }{
		{"hash-type", "UPDATE transactions SET tx_hash=CAST(tx_hash AS BLOB) WHERE request_id='ack2284-sibling'"},
		{"value-nul", "UPDATE transactions SET value_wei=value_wei||char(0)||'hidden' WHERE request_id='ack2284-sibling'"},
		{"recipient", "UPDATE transactions SET to_address='0x000000000000000000000000000000000000bEEF' WHERE request_id='ack2284-sibling'"},
		{"delete", "DELETE FROM transactions WHERE request_id='ack2284-sibling'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"ack2284-current", "ack2284-sibling"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES ('ack2284-sibling','0x1234','0x1234','0x1234','1','sent','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 12)
			if err := s.PrepareSignedTransaction(ctx, "ack2284-current", hash, signed, 12, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2284_corrupt AFTER INSERT ON transactions BEGIN `+tc.stmt+`; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, "ack2284-current", domain.Transaction{Hash: hash}); err == nil {
				t.Fatal("Ack accepted historical transaction tamper")
			}
			var status string
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='ack2284-current'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id='ack2284-current'`).Scan(&n); err != nil {
				t.Fatal(err)
			}
			if status != "sending" || n != 0 {
				t.Fatalf("rollback status=%s count=%d", status, n)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2284_corrupt`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, "ack2284-current", domain.Transaction{Hash: hash}); err != nil {
				t.Fatalf("legitimate retry: %v", err)
			}
		})
	}
}
