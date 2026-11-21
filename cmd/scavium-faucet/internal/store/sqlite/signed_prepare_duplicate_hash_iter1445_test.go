package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1445: a corrupted historical journal with two resolved owners of one
// signed payload must not authorize an unrelated new payout. Diagnostic reads
// remain unchanged; only the durable preparation boundary fails closed.
func TestPrepare1445RejectsDuplicateResolvedHashHistory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, raw, sender := signedFixture93(t, 37)
	for _, id := range []string{"old-a1445", "old-b1445", "fresh1445"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	oldHash := common.HexToHash("0xabcde").Hex()
	for i, id := range []string{"old-a1445", "old-b1445"} {
		prior := oldHash
		if i == 1 {
			prior = strings.ToUpper(prior)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,x'01',?,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, prior, i+100, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.PrepareSignedTransaction(ctx, "fresh1445", hash, raw, 37, sender, 31337); err == nil || !strings.Contains(err.Error(), "duplicate transaction hash history") {
		t.Fatalf("corrupt journal accepted: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='fresh1445'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial commit count=%d err=%v", count, err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM signed_transaction_attempts WHERE claim_id='old-b1445'`); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "fresh1445", hash, raw, 37, sender, 31337); err != nil {
		t.Fatalf("valid preparation rejected: %v", err)
	}
}

// Iter1446: a second independent SQLite handle must observe contradictory
// history committed by the first handle. The check and INSERT use one snapshot.
func TestPrepare1446CrossConnectionDuplicateHashBarrier(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, path string
	if err := first.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	hash, raw, sender := signedFixture93(t, 38)
	for _, id := range []string{"old-a1446", "old-b1446", "fresh1446"} {
		if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []string{"old-a1446", "old-b1446"} {
		historicalHash := common.HexToHash("0xabcde").Hex()
		if i == 1 {
			historicalHash = strings.ToUpper(historicalHash)
		}
		if _, err := first.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,x'01',?,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, historicalHash, i+100, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if err := second.PrepareSignedTransaction(ctx, "fresh1446", hash, raw, 38, sender, 31337); err == nil || !strings.Contains(err.Error(), "duplicate transaction hash history") {
		t.Fatalf("cross-connection corrupt history accepted: %v", err)
	}
	var n int
	if err := first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='fresh1446'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("partial commit %d: %v", n, err)
	}
}
