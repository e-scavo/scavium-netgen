package sqlite

import (
	"context"
	"database/sql"
	"github.com/ethereum/go-ethereum/common"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2106: Ack must respect a live reconciliation owner on a distinct SQLite
// handle. A rejected acknowledgement must preserve both the sending claim and
// the unresolved signed journal; releasing the fence permits a fresh Ack.
func TestAck2106CrossHandleFencePreservesSignedJournal(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(new(int), new(string), &path); err != nil {
		t.Fatal(err)
	}
	owner, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	token, err := owner.AcquireReconciliationFence(ctx, "owner-2106", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if err := s.Ack(ctx, id, evidence); err == nil {
		t.Fatal("Ack bypassed foreign reconciliation lease")
	}
	var status string
	var resolved sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || resolved.Valid {
		t.Fatalf("rejected Ack mutated state: status=%q resolved=%v", status, resolved)
	}
	if err := owner.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, evidence); err != nil {
		t.Fatalf("Ack after lease release: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || !resolved.Valid {
		t.Fatalf("Ack not atomic: status=%q resolved=%v", status, resolved)
	}
}

// Iter2107: after a lease handover, the former owner cannot release the
// successor's lease, and Ack must stay blocked until the successor releases.
func TestAck2107CrossHandleFenceHandover(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(new(int), new(string), &path); err != nil {
		t.Fatal(err)
	}
	owner, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	first, err := owner.AcquireReconciliationFence(ctx, "first-2107", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.ReleaseReconciliationFence(ctx, *first); err != nil {
		t.Fatal(err)
	}
	successor, err := owner.AcquireReconciliationFence(ctx, "second-2107", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := owner.ReleaseReconciliationFence(ctx, *first); err == nil {
		t.Fatal("stale owner released successor")
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if err := s.Ack(ctx, id, evidence); err == nil {
		t.Fatal("Ack bypassed successor lease")
	}
	if err := owner.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, evidence); err != nil {
		t.Fatalf("Ack after successor release: %v", err)
	}
}
