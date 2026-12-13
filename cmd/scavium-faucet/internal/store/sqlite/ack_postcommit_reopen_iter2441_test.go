package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2441: a caller that loses its context after SQLite committed must not
// cause a second payout when a different process/connection retries the ACK.
// The committed transaction hash must remain the original signed hash.
func TestAck2441PostcommitCancellationIndependentReplay(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	writer, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	ctx := context.Background()
	if _, err := writer.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := writer.AcquireReconciliationFence(ctx, "ack2441-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := writer.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	defer cancel()
	reached := false
	checkpoint := context.WithValue(canceled, ackWriteCheckpointKey2304{}, func(step string) {
		if step == "postcommit" {
			reached = true
			cancel()
		}
	})
	if err := writer.Ack(checkpoint, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
		t.Fatalf("durable ACK: %v", err)
	}
	if !reached || canceled.Err() != context.Canceled {
		t.Fatal("postcommit cancellation not observed")
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	assertAck2301Durable(t, successor, claim)
	if err := successor.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("replay after reopen succeeded")
	}
	assertAck2301Durable(t, successor, claim)
}
