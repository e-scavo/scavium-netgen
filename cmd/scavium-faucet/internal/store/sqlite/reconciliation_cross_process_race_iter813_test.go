package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Two actual OS processes race to reconcile the same persisted signed attempt.
// A successful second commit would violate the exactly-once confirmation invariant.
func TestFencedRecovery813Child(t *testing.T) {
	if os.Getenv("SCAVIUM_RECOVERY_813_CHILD") != "1" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	store, err := Open(os.Getenv("SCAVIUM_RECOVERY_813_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	claim := os.Getenv("SCAVIUM_RECOVERY_813_CLAIM")
	var hash string
	if err := store.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	generation, err := strconv.ParseInt(os.Getenv("SCAVIUM_RECOVERY_813_GEN"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	expiry, err := time.Parse(time.RFC3339Nano, os.Getenv("SCAVIUM_RECOVERY_813_EXP"))
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	ready := os.Getenv("SCAVIUM_RECOVERY_813_READY")
	gate := os.Getenv("SCAVIUM_RECOVERY_813_GATE")
	if err := os.WriteFile(ready, []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(gate); err == nil {
			break
		} else if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			t.Fatal("start barrier timed out")
		case <-time.After(10 * time.Millisecond):
		}
	}
	token := ReconciliationFence{Generation: generation, Owner: os.Getenv("SCAVIUM_RECOVERY_813_OWNER"), ExpiresAt: expiry}
	err = store.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, token)
	if rpc.sends != 0 {
		t.Fatal("recovery rebroadcast a signed payout")
	}
	if err == nil {
		fmt.Println("RECOVERY813_SUCCESS")
	} else {
		fmt.Println("RECOVERY813_REJECTED")
	}
}

func TestFencedRecovery813SimultaneousSubprocesses(t *testing.T) {
	store, claim := setupSendingRPC235(t)
	defer store.Close()
	ctx := context.Background()
	var path, hash string
	if err := store.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := store.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	token, err := store.AcquireReconciliationFence(ctx, "parallel-813", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gate := filepath.Join(dir, "go")
	type child struct {
		cmd    *exec.Cmd
		ready  string
		output strings.Builder
	}
	children := make([]*child, 2)
	for i := 0; i < 2; i++ {
		c := &child{ready: filepath.Join(dir, fmt.Sprintf("ready-%d", i))}
		c.cmd = exec.Command(os.Args[0], "-test.run=^TestFencedRecovery813Child$", "-test.v")
		c.cmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY_813_CHILD=1", "SCAVIUM_RECOVERY_813_DB="+path, "SCAVIUM_RECOVERY_813_CLAIM="+claim, "SCAVIUM_RECOVERY_813_GEN="+strconv.FormatInt(token.Generation, 10), "SCAVIUM_RECOVERY_813_OWNER="+token.Owner, "SCAVIUM_RECOVERY_813_EXP="+token.ExpiresAt.Format(time.RFC3339Nano), "SCAVIUM_RECOVERY_813_READY="+c.ready, "SCAVIUM_RECOVERY_813_GATE="+gate)
		c.cmd.Stdout = &c.output
		c.cmd.Stderr = &c.output
		if err := c.cmd.Start(); err != nil {
			t.Fatal(err)
		}
		children[i] = c
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		ready := 0
		for _, c := range children {
			if _, err := os.Stat(c.ready); err == nil {
				ready++
			}
		}
		if ready == len(children) {
			break
		}
		if time.Now().After(deadline) {
			for _, c := range children {
				_ = c.cmd.Process.Kill()
				_ = c.cmd.Wait()
			}
			t.Fatal("children did not reach start barrier")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := os.WriteFile(gate, []byte("go"), 0600); err != nil {
		t.Fatal(err)
	}
	successes := 0
	for _, c := range children {
		err := c.cmd.Wait()
		output := c.output.String()
		if err != nil {
			t.Fatalf("child failed: %v: %s", err, output)
		}
		if strings.Contains(output, "RECOVERY813_SUCCESS") {
			successes++
		} else if !strings.Contains(output, "RECOVERY813_REJECTED") {
			t.Fatalf("missing child result: %s", output)
		}
	}
	if successes > 1 {
		t.Fatalf("two processes both confirmed the same payout: %d", successes)
	}
	// Both can lose to a competing observation. A safe retry must still be possible.
	if successes == 0 {
		header := &types.Header{Number: big.NewInt(100)}
		rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
		if err := store.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *token); err != nil {
			t.Fatalf("safe retry failed: %v", err)
		}
		if rpc.sends != 0 {
			t.Fatal("retry rebroadcast")
		}
	}
	var status string
	var proofs int
	if err := store.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
}
