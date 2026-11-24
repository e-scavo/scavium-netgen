package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestAck2283RejectsSiblingRequestTamper(t *testing.T) {
	for _, tc := range []struct{ name, action string }{
		{"amount", "UPDATE requests SET amount_wei='999' WHERE id='ack2283-sibling'"},
		{"status-type", "UPDATE requests SET status=CAST(status AS BLOB) WHERE id='ack2283-sibling'"},
		{"nul", "UPDATE requests SET address=address || char(0) || 'hidden' WHERE id='ack2283-sibling'"},
		{"delete", "DELETE FROM requests WHERE id='ack2283-sibling'"},
		{"insert", "INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('ack2283-injected','0x0000000000000000000000000000000000001234','1','pending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"ack2283-current", "ack2283-sibling"} {
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			hash, signed, sender := signedFixture93(t, 12)
			if err := s.PrepareSignedTransaction(ctx, "ack2283-current", hash, signed, 12, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2283_tamper AFTER INSERT ON transactions BEGIN `+tc.action+`; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, "ack2283-current", domain.Transaction{Hash: hash}); err == nil {
				t.Fatal("Ack accepted sibling request tamper")
			}
			var status string
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='ack2283-current'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id='ack2283-current'`).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if status != "sending" || count != 0 {
				t.Fatalf("rollback status=%s transactions=%d", status, count)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2283_tamper`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, "ack2283-current", domain.Transaction{Hash: hash}); err != nil {
				t.Fatalf("legitimate retry: %v", err)
			}
		})
	}
}
