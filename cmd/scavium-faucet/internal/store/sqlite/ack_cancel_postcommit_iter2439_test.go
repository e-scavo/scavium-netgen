package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2439: cancellation after a successful commit cannot undo durable ACK.
// The caller may lose its context before observing success; recovery must
// inspect persisted evidence rather than retrying a second payout.
func TestAck2439CancelAfterCommitPreservesDurablePayout(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(ctx, "ack2439-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	defer cancel()
	reached := false
	checkpoint := context.WithValue(cancelled, ackWriteCheckpointKey2304{}, func(step string) {
		if step == "postcommit" {
			reached = true
			cancel()
		}
	})
	if err = s.Ack(checkpoint, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
		t.Fatalf("committed Ack returned error: %v", err)
	}
	if !reached || cancelled.Err() != context.Canceled {
		t.Fatal("postcommit cancellation checkpoint not reached")
	}
	assertAck2301Durable(t, s, claim)
	if err = s.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("replay of durable payout succeeded")
	}
	assertAck2301Durable(t, s, claim)
}
