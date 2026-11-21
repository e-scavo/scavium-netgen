package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1448: an unrelated new payout cannot be authorized while two old
// claims attribute the same EVM transaction hash to different recipients.
// The diagnostic read APIs remain unchanged.
func TestPrepare1448RejectsCrossClaimHistoricalTransferHash(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, raw, sender := signedFixture93(t, 48)
	for _, id := range []string{"old-a1448", "old-b1448", "fresh1448"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	oldHash := common.HexToHash("0x1448").Hex()
	for i, id := range []string{"old-a1448", "old-b1448"} {
		h := oldHash
		if i == 1 {
			h = strings.ToUpper(h)
		}
		_, err := s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at) VALUES(?,?,?,?,'1','confirmed',1,21000,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, h, sender.Hex(), sender.Hex())
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := s.PrepareSignedTransaction(ctx, "fresh1448", hash, raw, 48, sender, 31337); err == nil || !strings.Contains(err.Error(), "historical transfer hash assigned to multiple claims") {
		t.Fatalf("ambiguous transfer history accepted: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='fresh1448'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial journal count=%d err=%v", count, err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM transactions WHERE request_id='old-b1448'`); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "fresh1448", hash, raw, 48, sender, 31337); err != nil {
		t.Fatalf("valid unrelated preparation rejected: %v", err)
	}
}

// Iter1449: a different process-equivalent SQLite handle must see the
// committed contradictory transfer inventory before its own signed INSERT.
func TestPrepare1449CrossConnectionTransferHistoryBarrier(t *testing.T) {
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
	hash, raw, sender := signedFixture93(t, 49)
	for _, id := range []string{"old-a1449", "old-b1449", "fresh1449"} {
		if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	oldHash := common.HexToHash("0x1449").Hex()
	for i, id := range []string{"old-a1449", "old-b1449"} {
		h := oldHash
		if i == 1 {
			h = strings.ToUpper(h)
		}
		if _, err := first.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at) VALUES(?,?,?,?,'1','confirmed',1,21000,'2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, h, sender.Hex(), sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if err := second.PrepareSignedTransaction(ctx, "fresh1449", hash, raw, 49, sender, 31337); err == nil || !strings.Contains(err.Error(), "historical transfer hash assigned to multiple claims") {
		t.Fatalf("second handle accepted conflicting transfers: %v", err)
	}
	var count int
	if err := first.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='fresh1449'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial journal count=%d err=%v", count, err)
	}
}
