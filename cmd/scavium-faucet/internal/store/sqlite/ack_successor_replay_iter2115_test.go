package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2115: a successor must not acknowledge a prepared payout while holding
// its own live reconciliation lease, and a stale writer must not replay an
// acknowledgement after the successor completes it through another handle.
// This combines lease succession, journal resolution, and replay persistence.
func TestAck2115SuccessorLeaseAndReopenedReplay(t *testing.T) {
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path, hash string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	token, err := successor.AcquireReconciliationFence(ctx, "successor-2115", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, id, evidence); err == nil {
		t.Fatal("stale handle acknowledged under successor lease")
	}
	if err := successor.Ack(ctx, id, evidence); err == nil {
		t.Fatal("successor bypassed its own reconciliation lease")
	}
	if err := successor.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	if err := successor.Ack(ctx, id, evidence); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := reopened.Ack(ctx, id, evidence); err == nil {
		t.Fatal("reopened stale acknowledgement accepted")
	}
	var status string
	var resolved sql.NullString
	var txCount int
	if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if err := reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&txCount); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || !resolved.Valid || txCount != 1 {
		t.Fatalf("journal replay invariant: status=%s resolved=%v count=%d", status, resolved, txCount)
	}
}
