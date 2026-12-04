package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A durable ACK witness must not certify a corrupted RLP journal, even if the
// hash column and the terminal transaction row still agree.
func TestAck6250InspectionRejectsCorruptSignedLineage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change string
	}{
		{"payload", `UPDATE signed_transaction_attempts SET signed_tx=x'00' WHERE claim_id=?`},
		{"nonce", `UPDATE signed_transaction_attempts SET nonce=nonce+1 WHERE claim_id=?`},
		{"chain", `UPDATE signed_transaction_attempts SET chain_id=chain_id+1 WHERE claim_id=?`},
		{"signer", `UPDATE signed_transaction_attempts SET sender_address='0x0000000000000000000000000000000000000001' WHERE claim_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := Open(filepath.Join(t.TempDir(), "lineage.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 95)
			id := "ack6250-lineage"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 95, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
				t.Fatalf("valid ACK rejected: %v %v", ok, e)
			}
			if _, err = s.db.ExecContext(ctx, tc.change, id); err != nil {
				t.Fatal(err)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
				t.Fatalf("corrupt %s signed lineage accepted: %v %v", tc.name, ok, e)
			}
		})
	}
}

func TestAck6250PendingInspectionRejectsCorruptSignedLineage(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "pending-lineage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	hash, raw, sender := signedFixture93(t, 96)
	id := "ack6250-pending"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 96, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || ok {
		t.Fatalf("valid pending state rejected: %v %v", ok, e)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=x'00' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
		t.Fatalf("corrupt pending signed lineage accepted: %v %v", ok, e)
	}
}
