package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2440: a cancelled ACK at the last precommit checkpoint must leave
// durable signed evidence recoverable from a separately opened SQLite store.
// The second store is intentionally opened before cancellation so that its
// connection pool cannot inherit any transaction-local state from the writer.
func TestAck2440CanceledPrecommitIndependentConnectionRecovery(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	writer, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	ctx := context.Background()
	if _, err := writer.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := writer.AcquireReconciliationFence(ctx, "ack2440-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := successor.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	defer cancel()
	reached := false
	checkpoint := context.WithValue(canceled, ackWriteCheckpointKey2304{}, func(step string) {
		if step == "precommit" {
			reached = true
			cancel()
		}
	})
	err = writer.Ack(checkpoint, claim, domain.Transaction{Hash: common.HexToHash(hash)})
	if !reached || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected precommit cancellation, reached=%v err=%v", reached, err)
	}
	// Read the rollback from the independent connection before attempting recovery.
	var status string
	var pending, payouts int
	if err := successor.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&payouts); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || pending != 1 || payouts != 0 {
		t.Fatalf("rollback invisible to successor: status=%s pending=%d payouts=%d", status, pending, payouts)
	}
	if err := successor.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
		t.Fatalf("successor ACK: %v", err)
	}
	assertAck2301Durable(t, successor, claim)
	if err := writer.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
		t.Fatal("original writer replayed recovered payout")
	}
	assertAck2301Durable(t, successor, claim)
}
