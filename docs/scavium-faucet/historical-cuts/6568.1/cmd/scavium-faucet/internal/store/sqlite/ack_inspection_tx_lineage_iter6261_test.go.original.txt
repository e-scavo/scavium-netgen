package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A cryptographically valid journal does not make an independently edited
// transaction metadata row trustworthy after the ACK response was lost.
func TestAck6261InspectionRejectsTransactionMetadataDrift(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"sender", `UPDATE transactions SET from_address='0x000000000000000000000000000000000000beef' WHERE request_id=?`},
		{"recipient", `UPDATE transactions SET to_address='0x000000000000000000000000000000000000beef' WHERE request_id=?`},
		{"value", `UPDATE transactions SET value_wei='17' WHERE request_id=?`},
		{"negative_block", `UPDATE transactions SET block_number=-1 WHERE request_id=?`},
		{"negative_gas", `UPDATE transactions SET gas_used=-1 WHERE request_id=?`},
		{"blob_from", `UPDATE transactions SET from_address=CAST(from_address AS BLOB) WHERE request_id=?`},
		{"blob_value", `UPDATE transactions SET value_wei=CAST(value_wei AS BLOB) WHERE request_id=?`},
		{"blob_block", `UPDATE transactions SET block_number=CAST(block_number AS BLOB) WHERE request_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "ack6261.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 202)
			id := "ack6261"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 202, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
				t.Fatalf("valid baseline: ok=%v err=%v", ok, e)
			}
			if _, err = s.db.ExecContext(ctx, tc.sql, id); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
				t.Fatalf("modified transaction %s accepted: ok=%v err=%v", tc.name, ok, e)
			}
		})
	}
}

func TestAck6261InspectionRetainsLegacyOptionalMetadata(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "legacy6261.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 203)
	id := "ack6261-legacy"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 203, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	// A formerly optional field may be populated with the *correct* signed metadata.
	if _, err = s.db.ExecContext(ctx, `UPDATE transactions SET from_address=?,to_address=?,value_wei='1' WHERE request_id=?`, sender.Hex(), common.HexToAddress("0x1234").Hex(), id); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
		t.Fatalf("matching optional metadata rejected: %v %v", ok, e)
	}
}
