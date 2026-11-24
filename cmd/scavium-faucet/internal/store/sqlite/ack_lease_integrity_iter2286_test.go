package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestAck2286RejectsLeaseAuthorityTamper(t *testing.T) {
	for _, tc := range []struct{ name, stmt string }{
		{"owner", "UPDATE reconciliation_fence SET owner='forged' WHERE id=1"},
		{"expiry", "UPDATE reconciliation_fence SET expires_at='2099-01-01T00:00:00Z' WHERE id=1"},
		{"type", "UPDATE reconciliation_fence SET owner=CAST(owner AS BLOB) WHERE id=1"},
		{"generation", "UPDATE reconciliation_fence SET generation=generation+1 WHERE id=1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('ack2286-current',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 12)
			if err := s.PrepareSignedTransaction(ctx, "ack2286-current", hash, signed, 12, sender, 31337); err != nil {
				t.Fatal(err)
			}
			var ownerBefore, expiryBefore string
			var genBefore int64
			if err := s.db.QueryRowContext(ctx, `SELECT generation,owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&genBefore, &ownerBefore, &expiryBefore); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2286_corrupt AFTER INSERT ON transactions BEGIN `+tc.stmt+`; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, "ack2286-current", domain.Transaction{Hash: hash}); err == nil {
				t.Fatal("Ack accepted altered lease authority")
			}
			var ownerAfter, expiryAfter string
			var genAfter int64
			if err := s.db.QueryRowContext(ctx, `SELECT generation,owner,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&genAfter, &ownerAfter, &expiryAfter); err != nil {
				t.Fatal(err)
			}
			if ownerBefore != ownerAfter || expiryBefore != expiryAfter || genBefore != genAfter {
				t.Fatal("lease tamper survived rollback")
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2286_corrupt`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, "ack2286-current", domain.Transaction{Hash: hash}); err != nil {
				t.Fatalf("legitimate retry: %v", err)
			}
		})
	}
}
