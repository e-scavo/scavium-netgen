package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2437: cancellation after all SQL writes but before Commit must leave
// the signed journal and reservation recoverable. This is a deterministic
// precommit boundary, not a claim about cancellation inside SQLite Commit.
func TestAck2437CancelAtPrecommitRollsBack(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "ack2437-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	reached := false
	checkpoint := context.WithValue(cancelled, ackWriteCheckpointKey2304{}, func(step string) {
		if step == "precommit" {
			reached = true
			cancel()
		}
	})
	err = s.Ack(checkpoint, claim, domain.Transaction{Hash: common.HexToHash(hash)})
	if !reached {
		t.Fatal("Ack did not reach precommit")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	var count, pending int
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if count != 0 || pending != 1 || status != "sending" {
		t.Fatalf("cancelled Ack leaked writes: count=%d pending=%d status=%s", count, pending, status)
	}
	if err := s.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
		t.Fatalf("successor recovery: %v", err)
	}
	assertAck2301Durable(t, s, claim)
	if err := s.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("replayed Ack succeeded")
	}
}
