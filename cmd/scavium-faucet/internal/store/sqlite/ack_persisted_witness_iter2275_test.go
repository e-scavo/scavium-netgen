package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestAck2275RejectsTamperedTransactionHashStorage(t *testing.T) {
	for _, tc := range []struct{ name, expr string }{
		{"blob", "CAST(NEW.tx_hash AS BLOB)"},
		{"case", "upper(NEW.tx_hash)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id := "ack2275-" + tc.name
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			hash, signed, sender := signedFixture93(t, 12)
			if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2275_corrupt AFTER INSERT ON transactions BEGIN UPDATE transactions SET tx_hash=`+tc.expr+` WHERE request_id=NEW.request_id; END`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
				t.Fatal("Ack accepted corrupted transaction witness")
			}
			var status string
			var pending, rows int
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&rows); err != nil {
				t.Fatal(err)
			}
			if status != "sending" || pending != 1 || rows != 0 {
				t.Fatalf("non-atomic rejection: %s %d %d", status, pending, rows)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2275_corrupt`); err != nil {
				t.Fatal(err)
			}
			if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatalf("valid retry: %v", err)
			}
		})
	}
}

// Iter2276: a TEXT-to-BLOB rewrite of sent status must not become durable.
func TestAck2276RejectsTamperedRequestStatusStorage(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack2276-status"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2276_corrupt AFTER UPDATE OF status ON requests BEGIN UPDATE requests SET status=CAST(NEW.status AS BLOB) WHERE id=NEW.id; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("Ack accepted BLOB request status")
	}
	var status, typ string
	var pending, rows int
	if err := s.db.QueryRowContext(ctx, `SELECT status,typeof(status) FROM requests WHERE id=?`, id).Scan(&status, &typ); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || typ != "text" || pending != 1 || rows != 0 {
		t.Fatalf("non-atomic rejection: %s %s %d %d", status, typ, pending, rows)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2276_corrupt`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("valid retry: %v", err)
	}
}

// Iter2277: an AFTER INSERT trigger must not redirect the durable payout
// destination while preserving the expected transaction hash.
func TestAck2277RejectsTamperedTransactionRecipient(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "ack2277-recipient"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER ack2277_corrupt AFTER INSERT ON transactions BEGIN UPDATE transactions SET to_address='0x000000000000000000000000000000000000bEEF' WHERE request_id=NEW.request_id; END`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("Ack accepted redirected transaction witness")
	}
	var status string
	var pending, rows int
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || pending != 1 || rows != 0 {
		t.Fatalf("non-atomic rejection: %s %d %d", status, pending, rows)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER ack2277_corrupt`); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("valid retry: %v", err)
	}
}
