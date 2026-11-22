package sqlite

import (
	"context"
	"encoding/json"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1860/1861: the process holding a durable lease is SIGKILLed while a
// signed payout is pending. A successor must resume the same journal without
// retransmitting it; the dead owner's generation must never confirm it.
func TestIter1860SIGKILLPendingSignedPayoutSuccessor(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGKILL")
	}
	seed, claim := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := seed.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(t.TempDir(), "owner.json")
	cmd := exec.Command(os.Args[0], "-test.run=^TestIter1859SIGKILLLeaseOwnerChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_1859_CHILD=yes", "SCAVIUM_1859_DB="+path, "SCAVIUM_1859_READY="+ready)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	var old ReconciliationFence
	deadline := time.Now().Add(8 * time.Second)
	for {
		b, err := os.ReadFile(ready)
		if err == nil {
			if err = json.Unmarshal(b, &old); err != nil {
				t.Fatal(err)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not acquire lease")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("child was not killed")
	}
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	if _, err := successor.AcquireReconciliationFence(ctx, "premature-1860", time.Second); err == nil {
		t.Fatal("killed owner lease prematurely released")
	}
	time.Sleep(1050 * time.Millisecond)
	next, err := successor.AcquireReconciliationFence(ctx, "successor-1860", 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation != old.Generation+1 {
		t.Fatalf("generation old=%d next=%d", old.Generation, next.Generation)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	// Iter1861: the stale token cannot finalize before the successor does.
	if err := seed.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, old); err == nil {
		t.Fatal("stale generation confirmed signed payout")
	}
	var before string
	if err := seed.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&before); err != nil || before != "sending" {
		t.Fatalf("stale owner modified status %q: %v", before, err)
	}
	if err := successor.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *next); err != nil {
		t.Fatal(err)
	}
	assertSingleConfirmation1076(t, successor, claim)
	if err := seed.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, old); err == nil {
		t.Fatal("stale generation replay succeeded")
	}
	assertSingleConfirmation1076(t, successor, claim)
	var journalCount int
	if err := successor.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&journalCount); err != nil || journalCount != 1 {
		t.Fatalf("journal count=%d err=%v", journalCount, err)
	}
	if rpc.sends != 0 {
		t.Fatalf("recovery rebroadcast signed payout %d times", rpc.sends)
	}
}
