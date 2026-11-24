package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter2274: the exact journal resolution postcondition is enforced after a
// real SIGKILL and successor takeover, not only in fresh in-memory fixtures.
func TestAck2274SIGKILLJournalResolutionTamperRollback(t *testing.T) {
	path, claim := setupKilledWriter1085(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	// The killed process leaves a durable prepared attempt and a pending claim.
	// The stale lease is not allowed to grant Ack; expire it and acquire/release
	// a successor generation before exercising the journal mutation.
	if _, err = s.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at='2000-01-01T00:00:00Z' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	successor, err := s.AcquireReconciliationFence(ctx, "ack2274-successor", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseReconciliationFence(ctx, *successor); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER ack2274_corrupt AFTER UPDATE OF resolved_at ON signed_transaction_attempts BEGIN UPDATE signed_transaction_attempts SET resolved_at='2000-01-01T00:00:00Z' WHERE claim_id=NEW.claim_id; END`); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if err = s.Ack(ctx, claim, evidence); err == nil {
		t.Fatal("SIGKILL recovery acknowledged corrupted journal")
	}
	assertPendingWithoutProof320(t, s, claim)
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER ack2274_corrupt`); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, claim, evidence); err != nil {
		t.Fatalf("legitimate post-crash Ack: %v", err)
	}
}
