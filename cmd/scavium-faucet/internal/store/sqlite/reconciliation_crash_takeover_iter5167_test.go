package sqlite

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Iter5167: the process owning a durable fence can disappear without running
// deferred cleanup. The next process must wait for expiry, acquire a higher
// generation, and reject any stale attempt to release the successor's fence.
func TestRecovery5167CrashHoldingFenceChild(t *testing.T) {
	if os.Getenv("SCAVIUM_5167_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_5167_DB"))
	if err != nil {
		t.Fatal(err)
	}
	token, err := s.AcquireReconciliationFence(context.Background(), "crashed-recovery-5167", 450*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("SCAVIUM_5167_TOKEN"), []byte(fmt.Sprintf("%d", token.Generation)), 0600); err != nil {
		t.Fatal(err)
	}
	// Deliberately terminate without Close/Release; SQLite must recover from a
	// real process exit, not an in-process simulated failure.
	os.Exit(0)
}

func TestRecovery5168CrashTakeoverAcrossProcesses(t *testing.T) {
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	tokenPath := t.TempDir() + "/generation"
	cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery5167CrashHoldingFenceChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_5167_CHILD=1", "SCAVIUM_5167_DB="+path, "SCAVIUM_5167_TOKEN="+tokenPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("crash child: %v: %s", err, out)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, err := reopened.AcquireReconciliationFence(context.Background(), "successor-5168", time.Second); err == nil {
		t.Fatal("acquired live fence held by terminated predecessor")
	}
	var predecessor int64
	if err := reopened.db.QueryRow(`SELECT generation FROM reconciliation_fence WHERE id=1`).Scan(&predecessor); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	var successor *ReconciliationFence
	for time.Now().Before(deadline) {
		successor, err = reopened.AcquireReconciliationFence(context.Background(), "successor-5168", 3*time.Second)
		if err == nil {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("successor cannot take over expired fence: %v", err)
	}
	if successor.Generation <= predecessor {
		t.Fatalf("fence generation did not advance: %d -> %d", predecessor, successor.Generation)
	}
	// A stale predecessor cannot clear the newly acquired generation.
	stale := ReconciliationFence{Generation: predecessor, Owner: "crashed-recovery-5167", ExpiresAt: time.Now().Add(time.Second)}
	if err := reopened.ReleaseReconciliationFence(context.Background(), stale); err == nil {
		t.Fatal("stale predecessor released successor fence")
	}
	if err := reopened.ReleaseReconciliationFence(context.Background(), *successor); err != nil {
		t.Fatalf("successor release: %v", err)
	}
	var hash string
	if err := reopened.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	result, err := reopened.ReconcileConfirmedSignedTransactionsOnce345(context.Background(), rpc, 3, "recovered-5169", 3*time.Second, 1)
	if err != nil {
		t.Fatalf("post-crash durable reconciliation: %v", err)
	}
	if result.Resolved != 1 || rpc.sends != 0 {
		t.Fatalf("post-crash recovery result=%+v broadcasts=%d", result, rpc.sends)
	}
	var status string
	if err := reopened.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" {
		t.Fatalf("post-crash request status %q", status)
	}
	// Iter5170: a fresh independent process must not replay the already
	// committed observation or rebroadcast the signed transaction.
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	replay := exec.Command(os.Args[0], "-test.run=^TestRecovery5161CompetingOperatorChild$")
	replay.Env = append(os.Environ(), "SCAVIUM_5161_CHILD=1", "SCAVIUM_5161_DB="+path, "SCAVIUM_5161_CLAIM="+id, "SCAVIUM_5161_ID=post-crash")
	if out, err := replay.CombinedOutput(); err != nil {
		t.Fatalf("post-crash replay: %v: %s", err, out)
	}
	verify, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer verify.Close()
	var observations, unresolved int
	if err := verify.db.QueryRow(`SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil {
		t.Fatal(err)
	}
	if err := verify.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if observations != 1 || unresolved != 0 {
		t.Fatalf("post-crash replay changed journal: observations=%d unresolved=%d", observations, unresolved)
	}
}
