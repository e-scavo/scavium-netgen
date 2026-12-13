package sqlite

import (
	"bufio"
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3901: a process dies after the durable RPC barrier is released but
// after it acquires the reconciliation fence. A different process must
// recover from the persisted journal without broadcasting a second time.
func TestBroadcast3901KillAfterHandoffSuccessorReconciles(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "handoff-crash.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	hash, raw, sender := signedFixture93(t, 3901)
	claim := "handoff-crash-3901"
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, hash, raw, 3901, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, hash); err != nil {
		t.Fatal(err)
	}
	s.broadcastLockMu.Lock()
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	s.broadcastLockMu.Unlock()
	header := &types.Header{Number: big.NewInt(100), Extra: []byte("3901")}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, rpc, 3); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestBroadcast3901CrashChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_3901_CHILD=yes", "SCAVIUM_3901_DB="+path)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ready := make(chan error, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if strings.Contains(scanner.Text(), "HANDOFF3901_READY") {
				ready <- nil
				return
			}
		}
		ready <- fmt.Errorf("child exited without readiness: %v", scanner.Err())
	}()
	select {
	case err = <-ready:
		if err != nil {
			cmd.Process.Kill()
			cmd.Wait()
			t.Fatal(err)
		}
	case <-time.After(12 * time.Second):
		cmd.Process.Kill()
		cmd.Wait()
		t.Fatal("child readiness timeout")
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err == nil {
		t.Fatal("child was not killed")
	}
	recovered, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	if _, err = recovered.AcquireReconciliationFence(ctx, "premature-3902", time.Minute); err == nil {
		t.Fatal("crashed process lease was stolen before expiry")
	}
	if _, err = recovered.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	fence, err := recovered.AcquireReconciliationFence(ctx, "successor-3901", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := recovered.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Resolved != 1 {
		t.Fatalf("resolved=%d", summary.Resolved)
	}
	if err = recovered.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	fence, err = recovered.AcquireReconciliationFence(ctx, "second-successor-3901", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	summary, err = recovered.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Resolved != 0 || rpc.sends != 0 {
		t.Fatalf("duplicate resolution=%d sends=%d", summary.Resolved, rpc.sends)
	}
	if err = recovered.ReleaseReconciliationFence(ctx, *fence); err != nil {
		t.Fatal(err)
	}
	var status string
	var proofs, pending, barriers int
	if err = recovered.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err = recovered.db.QueryRowContext(ctx, `SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil {
		t.Fatal(err)
	}
	if err = recovered.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if err = recovered.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&barriers); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" || proofs != 1 || pending != 0 || barriers != 0 {
		t.Fatalf("status=%s proofs=%d pending=%d barriers=%d", status, proofs, pending, barriers)
	}
}

func TestBroadcast3901CrashChild(t *testing.T) {
	if os.Getenv("SCAVIUM_3901_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_3901_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var count int
	if err = s.db.QueryRowContext(context.Background(), `SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("barrier still active: %d", count)
	}
	if _, err = s.AcquireReconciliationFence(context.Background(), "crashed-owner-3902", time.Minute); err != nil {
		t.Fatal(err)
	}
	fmt.Println("HANDOFF3901_READY")
	os.Stdout.Sync()
	select {}
}
