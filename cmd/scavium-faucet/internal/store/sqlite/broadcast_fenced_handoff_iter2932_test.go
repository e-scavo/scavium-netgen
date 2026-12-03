// Iter2932: the real fenced reconciler, rather than a direct ACK call,
// completes a SIGKILL-stranded signed transfer across three OS processes.
package sqlite

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
)

// Iter2929: simulate a crashed RPC sender, a separate recovery process, and a
// third process observing the durable ACK. This is an offline lifecycle test:
// canonical evidence is represented by the known signed fixture, NOT by an RPC.
func TestBroadcast2932SIGKILLFencedReconcilerAndIndependentObserver(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux SIGKILL required")
	}
	path := filepath.Join(t.TempDir(), "rpc-recovery.db")
	ready := filepath.Join(t.TempDir(), "ready")
	child := exec.Command(os.Args[0], "-test.run=^TestBroadcast2915SIGKILLChild$")
	// The child may be running 100+ schema upgrades under concurrent test load.
	// Capture any startup failure rather than reporting only a missing marker.
	startupLog, logErr := os.CreateTemp(t.TempDir(), "subprocess-*.log")
	if logErr != nil {
		t.Fatal(logErr)
	}
	defer startupLog.Close()
	child.Stdout, child.Stderr = startupLog, startupLog
	child.Env = append(os.Environ(), "SCAVIUM_2915_CHILD=yes", "SCAVIUM_2915_DB="+path, "SCAVIUM_2915_READY="+ready)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	deadline := time.Now().Add(45 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			output, _ := os.ReadFile(startupLog.Name())
			t.Fatalf("sender never entered RPC window: child output: %s", output)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil {
		t.Fatal("sender did not die")
	}
	recovery := exec.Command(os.Args[0], "-test.run=^TestBroadcast2932RecoveryChild$")
	recovery.Env = append(os.Environ(), "SCAVIUM_2932_RECOVER=yes", "SCAVIUM_2932_DB="+path)
	if out, err := recovery.CombinedOutput(); err != nil {
		t.Fatalf("recovery failed: %v\n%s", err, out)
	}
	observer := exec.Command(os.Args[0], "-test.run=^TestBroadcast2932ObserverChild$")
	observer.Env = append(os.Environ(), "SCAVIUM_2932_OBSERVE=yes", "SCAVIUM_2932_DB="+path)
	if out, err := observer.CombinedOutput(); err != nil {
		t.Fatalf("observer failed: %v\n%s", err, out)
	}
}

func TestBroadcast2932RecoveryChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2932_RECOVER") != "yes" {
		return
	}
	ctx := context.Background()
	s, err := Open(os.Getenv("SCAVIUM_2932_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "signed-rpc-killed-2915"
	var storedHash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	hash := common.HexToHash(storedHash)
	if _, err := s.AcquireReconciliationFence(ctx, "premature-recovery-2929", time.Minute); err == nil {
		t.Fatal("orphaned RPC window did not block reconciliation")
	}
	if _, err := s.AcquireReconciliationFence(ctx, "blocked-before-release-2932", time.Minute); err == nil {
		t.Fatal("fence accepted before release")
	}
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 11}, 3); err == nil {
		t.Fatal("insufficient confirmations released orphan barrier")
	}
	// Iter2930: a contradictory canonical header must not clear the crash barrier.
	wrongHeader := &types.Header{Number: big.NewInt(10), Extra: []byte("contradictory-block")}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: wrongHeader, head: 12}, 3); err == nil {
		t.Fatal("noncanonical receipt released crash barrier")
	}
	var retained int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=? AND tx_hash=?`, id, hash.Hex()).Scan(&retained); err != nil || retained != 1 {
		t.Fatalf("failed canonical proof changed marker: count=%d err=%v", retained, err)
	}
	if err := s.ReleaseVerifiedBroadcastBarrier2705(ctx, chainReader2703{receipt: receipt, header: header, head: 12}, 3); err != nil {
		t.Fatalf("canonical offline recovery release: %v", err)
	}
	if ok, err := s.InspectDurableAck2749(ctx, id, hash); err != nil || ok {
		t.Fatalf("barrier clearance falsely implies ACK: %v %v", ok, err)
	}
	fence, err := s.AcquireReconciliationFence(ctx, "canonical-recovery-2932", time.Minute)
	if err != nil {
		t.Fatalf("acquire recovery fence: %v", err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 12, header: header, receipt: receipt}
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil {
		t.Fatalf("fenced reconciler: %v", err)
	}
	if result.Inspected != 1 || result.Resolved != 1 || result.Unresolved != 0 || rpc.sends != 0 {
		t.Fatalf("unexpected reconciliation: %+v sends=%d", result, rpc.sends)
	}
	if err := s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	var proofs int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("reconciliation proof not durable: %d %v", proofs, err)
	}

}

func TestBroadcast2932ObserverChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2932_OBSERVE") != "yes" {
		return
	}
	ctx := context.Background()
	s, err := Open(os.Getenv("SCAVIUM_2932_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var storedHash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, "signed-rpc-killed-2915").Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	hash := common.HexToHash(storedHash)
	var proofs int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, "signed-rpc-killed-2915").Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("reconciliation proof not durable after handoff: %d %v", proofs, err)
	}
	var markers, txs, unresolved int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM broadcast_inflight").Scan(&markers); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM transactions WHERE request_id=?", "signed-rpc-killed-2915").Scan(&txs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL", "signed-rpc-killed-2915").Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if markers != 0 || txs != 1 || unresolved != 0 {
		t.Fatalf("inconsistent handoff markers=%d tx=%d unresolved=%d", markers, txs, unresolved)
	}
	// Iter2934: a post-confirmation reorg observation cannot reopen an already
	// durable signed payment, create a second confirmation, or authorize resend.
	// This tests replay protection, not a live-chain reorg notification service.
	reorgHeader := &types.Header{Number: big.NewInt(10), Extra: []byte("post-confirmation-reorg-2934")}
	reorgFence, err := s.AcquireReconciliationFence(ctx, "post-confirmation-reorg-2934", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	reorgRPC := &reconciliationRPC86{chainID: 31337, height: 12, header: reorgHeader, receipt: &types.Receipt{TxHash: hash, BlockHash: reorgHeader.Hash(), BlockNumber: big.NewInt(10), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	reorgResult, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, reorgRPC, 3, *reorgFence, 1)
	if err != nil || reorgResult.Inspected != 0 || reorgResult.Resolved != 0 || reorgRPC.sends != 0 {
		t.Fatalf("post-confirmation reorg replay: %+v sends=%d err=%v", reorgResult, reorgRPC.sends, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *reorgFence); err != nil {
		t.Fatal(err)
	}
	// Iter2935: an orphaned receipt (receipt block differs from canonical
	// header) must not reactivate a resolved signed transfer either.
	orphanFence, err := s.AcquireReconciliationFence(ctx, "post-confirmation-orphan-2935", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	orphanRPC := &reconciliationRPC86{chainID: 31337, height: 12, header: reorgHeader, receipt: &types.Receipt{TxHash: hash, BlockHash: (&types.Header{Number: big.NewInt(10), Extra: []byte("orphan-2935")}).Hash(), BlockNumber: big.NewInt(10), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	orphanResult, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, orphanRPC, 3, *orphanFence, 1)
	if err != nil || orphanResult.Inspected != 0 || orphanResult.Resolved != 0 || orphanRPC.sends != 0 {
		t.Fatalf("orphaned receipt replay: %+v sends=%d err=%v", orphanResult, orphanRPC.sends, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *orphanFence); err != nil {
		t.Fatal(err)
	}
	// Iter2936: a temporarily missing receipt after a chain reorg cannot
	// resurrect a terminal transfer or authorize a second payment.
	missingFence, err := s.AcquireReconciliationFence(ctx, "post-confirmation-missing-2936", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	missingRPC := &reconciliationRPC86{chainID: 31337, height: 12, header: reorgHeader}
	missingResult, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, missingRPC, 3, *missingFence, 1)
	if err != nil || missingResult.Inspected != 0 || missingResult.Resolved != 0 || missingRPC.sends != 0 {
		t.Fatalf("missing receipt replay: %+v sends=%d err=%v", missingResult, missingRPC.sends, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *missingFence); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, "signed-rpc-killed-2915").Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("post-confirmation reorg changed durable proof: %d %v", proofs, err)
	}
	// Iter2933: a fresh process must observe an empty reconciler batch after
	// canonical confirmation; no second RPC send or second proof is permitted.
	fence, err := s.AcquireReconciliationFence(ctx, "idempotent-observer-2933", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(10)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 12, header: header, receipt: &types.Receipt{TxHash: hash, BlockHash: header.Hash(), BlockNumber: big.NewInt(10), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	result, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil || result.Inspected != 0 || result.Resolved != 0 || rpc.sends != 0 {
		t.Fatalf("idempotent reconciler replay: %+v sends=%d err=%v", result, rpc.sends, err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	if err := s.AuthorizeSignedBroadcast(ctx, "signed-rpc-killed-2915", common.HexToHash(hash.Hex())); err == nil {
		t.Fatal("resolved signed payload reauthorized")
	}
}
