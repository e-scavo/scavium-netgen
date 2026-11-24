package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2190-2191: a committed resolved journal with a sending claim is
// inconsistent durable evidence. Acknowledgement must not silently rewrite
// its resolution time or produce a second transaction after restart.
func TestAck2190RejectsResolvedJournalSendingReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	const id = "resolved-replay-2190"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 12)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 12, sender, 31337); err != nil {
		t.Fatal(err)
	}
	other, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	resolved := formatTime(time.Now().UTC())
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, resolved, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("resolved replay accepted: %v", err)
	}
	var status, persisted string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&persisted); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || persisted != resolved {
		t.Fatalf("partial mutation: status=%s resolved=%s", status, persisted)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("inserted %d transaction rows", count)
	}
	// Iter2191: after an operator restores the original unresolved journal
	// state, the exact signed attempt can be acknowledged once normally.
	if _, err := other.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=NULL WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("repaired journal acknowledgement: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sent" {
		t.Fatalf("repaired claim status: %s", status)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("repaired claim transaction rows: %d", count)
	}
}
