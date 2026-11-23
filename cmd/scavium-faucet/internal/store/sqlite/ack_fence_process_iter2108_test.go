package sqlite

import (
	"context"
	"database/sql"
	"io"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2108: a genuinely independent OS process holds the reconciliation lease.
// Ack must not mutate either the claim or its signed journal while that process
// owns the fence. Once it releases, the same evidence may be acknowledged.
func TestAck2108CrossProcessLeaseBlocksSignedAck(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(new(int), new(string), &path); err != nil {
		t.Fatal(err)
	}
	child, input, output := startFence795Child(t, path, "release")
	readFence795Marker(t, output, "FENCE795_READY:")
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	ackCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := s.Ack(ackCtx, id, evidence); err == nil {
		t.Fatal("Ack bypassed independent process lease")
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
		t.Fatalf("rejected Ack mutated durable state: status=%q resolved=%v", status, resolved)
	}
	if _, err := io.WriteString(input, "release\n"); err != nil {
		t.Fatal(err)
	}
	readFence795Marker(t, output, "FENCE795_RELEASED")
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, evidence); err != nil {
		t.Fatalf("Ack after child release: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || !resolved.Valid {
		t.Fatalf("Ack did not resolve atomically: status=%q resolved=%v", status, resolved)
	}
}
