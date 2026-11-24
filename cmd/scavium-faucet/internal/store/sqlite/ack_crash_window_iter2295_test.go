package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2295-2297: after a real SIGKILL leaves a durable signed journal,
// simulate failure at each SQLite acknowledgement write boundary. The trigger
// aborts the write transaction, which must leave the journal unresolved and
// the reservation sending. A newly opened handle then completes exactly one
// acknowledgement; repeated acknowledgement cannot duplicate payout evidence.
func TestAck2295To2297SIGKILLWriteBoundaryRollbackAndRestart(t *testing.T) {
	cases := []struct{ name, trigger string }{
		{"2295_request_transition", `CREATE TRIGGER ack_crash_window AFTER UPDATE OF status ON requests WHEN NEW.status='sent' BEGIN SELECT RAISE(ABORT,'injected request transition failure'); END`},
		{"2296_transaction_insert", `CREATE TRIGGER ack_crash_window AFTER INSERT ON transactions BEGIN SELECT RAISE(ABORT,'injected transaction insertion failure'); END`},
		{"2297_journal_resolution", `CREATE TRIGGER ack_crash_window AFTER UPDATE OF resolved_at ON signed_transaction_attempts WHEN NEW.resolved_at IS NOT NULL BEGIN SELECT RAISE(ABORT,'injected journal resolution failure'); END`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path, claim := setupKilledWriter1085(t)
			s, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
				t.Fatal(err)
			}
			token, err := s.AcquireReconciliationFence(ctx, "ack-crash-window-"+tc.name, time.Minute)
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
			if _, err = s.db.ExecContext(ctx, tc.trigger); err != nil {
				t.Fatal(err)
			}
			evidence := domain.Transaction{Hash: common.HexToHash(hash)}
			if err = s.Ack(ctx, claim, evidence); err == nil {
				t.Fatal("injected write failure unexpectedly committed")
			}
			assertPendingWithoutProof320(t, s, claim)
			var unresolved int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&unresolved); err != nil || unresolved != 1 {
				t.Fatalf("journal rollback count=%d err=%v", unresolved, err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER ack_crash_window`); err != nil {
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			restarted, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer restarted.Close()
			if err = restarted.Ack(ctx, claim, evidence); err != nil {
				t.Fatalf("restart Ack: %v", err)
			}
			_ = restarted.Ack(ctx, claim, evidence)
			var txCount int
			var status string
			var resolved sql.NullString
			if err = restarted.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claim).Scan(&txCount); err != nil {
				t.Fatal(err)
			}
			if err = restarted.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if err = restarted.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&resolved); err != nil {
				t.Fatal(err)
			}
			if txCount != 1 || status != "sent" || !resolved.Valid {
				t.Fatalf("restart incomplete or duplicated: tx=%d status=%q resolved=%v", txCount, status, resolved)
			}
		})
	}
}
