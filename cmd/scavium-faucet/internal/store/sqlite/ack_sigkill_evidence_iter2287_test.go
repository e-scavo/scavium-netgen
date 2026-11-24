package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter2287-2288: verify the exact lease and RPC evidence witnesses against
// post-crash triggers, using the real SIGKILL helper and successor takeover.
func TestAck2287SIGKILLRejectsForgedSuccessorLease(t *testing.T) {
	testAckPostCrashTamper2287(t, `UPDATE reconciliation_fence SET expires_at='2099-01-01T00:00:00Z' WHERE id=1`)
}
func TestAck2288SIGKILLRejectsInjectedObservation(t *testing.T) {
	testAckPostCrashTamper2287(t, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES ('injected-after-kill','0x1234',1,'forged',0,0,0,'2026-01-01T00:00:00Z')`)
}
func testAckPostCrashTamper2287(t *testing.T, action string) {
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
	successor, err := s.AcquireReconciliationFence(ctx, "ack2287-successor", time.Minute)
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
	var countBefore int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_observations`).Scan(&countBefore); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER ack2287_corrupt AFTER INSERT ON transactions BEGIN `+action+`; END`); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if err = s.Ack(ctx, claim, evidence); err == nil {
		t.Fatal("Ack accepted forged post-SIGKILL evidence")
	}
	assertPendingWithoutProof320(t, s, claim)
	var countAfter int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_observations`).Scan(&countAfter); err != nil || countAfter != countBefore {
		t.Fatalf("observations survived rollback %d -> %d err=%v", countBefore, countAfter, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER ack2287_corrupt`); err != nil {
		t.Fatal(err)
	}
	if err = s.Ack(ctx, claim, evidence); err != nil {
		t.Fatalf("post-SIGKILL legitimate Ack: %v", err)
	}
}
