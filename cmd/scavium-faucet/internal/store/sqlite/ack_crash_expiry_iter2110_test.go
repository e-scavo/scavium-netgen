package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2110: process death does not release reconciliation ownership. A signed
// Ack must remain atomic and blocked until the crashed lease has expired;
// only then may a new owner complete the acknowledgement. This exercises a
// real subprocess and a fresh SQLite handle, not an in-memory mock.
func TestAck2110CrashedProcessLeaseExpiresBeforeSignedAck(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	child, _, out := startFence795Child(t, path, "crash")
	readFence795Marker(t, out, "FENCE795_READY:")
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if err := s.Ack(ctx, id, evidence); err == nil {
		t.Fatal("crashed process released live lease")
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
		t.Fatalf("Ack changed durable state before lease expiry: %q %v", status, resolved)
	}
	deadline := time.Now().Add(6 * time.Second)
	var token *ReconciliationFence
	for time.Now().Before(deadline) {
		var err error
		token, err = s.AcquireReconciliationFence(ctx, "successor-2110", time.Second)
		if err == nil {
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	if token == nil {
		t.Fatal("successor could not acquire expired crashed lease")
	}
	if err := s.Ack(ctx, id, evidence); err == nil {
		t.Fatal("Ack bypassed successor lease")
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, evidence); err != nil {
		t.Fatalf("Ack after successor release: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || !resolved.Valid {
		t.Fatalf("Ack did not atomically resolve after expiry: %q %v", status, resolved)
	}
}
