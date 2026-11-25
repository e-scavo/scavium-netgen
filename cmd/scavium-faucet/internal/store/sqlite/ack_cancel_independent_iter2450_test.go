package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2450: every intermediate Ack write boundary must roll back atomically
// across SQLite connections. The successor does not share the writer's handle.
func TestAck2450IndependentRecoveryAcrossAllWriteBoundaries(t *testing.T) {
	for _, boundary := range []string{"request", "transaction", "journal", "precommit"} {
		t.Run(boundary, func(t *testing.T) {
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
			_, err = writer.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano))
			if err != nil {
				t.Fatal(err)
			}
			token, err := writer.AcquireReconciliationFence(ctx, "ack2450-"+boundary, time.Minute)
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
				if step == boundary {
					reached = true
					cancel()
				}
			})
			err = writer.Ack(checkpoint, claim, domain.Transaction{Hash: common.HexToHash(hash)})
			if !reached || !errors.Is(err, context.Canceled) {
				t.Fatalf("checkpoint=%s reached=%v err=%v", boundary, reached, err)
			}
			var status string
			var pending, payouts, resolved int
			if err := successor.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claim).Scan(&resolved); err != nil {
				t.Fatal(err)
			}
			if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&payouts); err != nil {
				t.Fatal(err)
			}
			if status != "sending" || pending != 1 || resolved != 0 || payouts != 0 {
				t.Fatalf("partial durable ACK: status=%s pending=%d resolved=%d payouts=%d", status, pending, resolved, payouts)
			}
			if err := successor.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err != nil {
				t.Fatalf("successor: %v", err)
			}
			assertAck2301Durable(t, successor, claim)
			// Iter2451: prove the recovered payment retained the original signed
			// identity, not merely the expected number of transaction rows.
			var persistedHash string
			if err := writer.db.QueryRowContext(ctx, `SELECT tx_hash FROM transactions WHERE request_id=?`, claim).Scan(&persistedHash); err != nil {
				t.Fatal(err)
			}
			if common.HexToHash(persistedHash) != common.HexToHash(hash) {
				t.Fatalf("recovered transaction hash changed: got=%s want=%s", persistedHash, hash)
			}
			if err := writer.Ack(ctx, claim, domain.Transaction{Hash: common.HexToHash(hash)}); err == nil {
				t.Fatal("replay succeeded")
			}
		})
	}
}
