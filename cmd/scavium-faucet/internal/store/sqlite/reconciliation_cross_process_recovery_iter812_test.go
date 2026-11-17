package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// TestFencedRecovery812Child is executed in a separate OS process, not a goroutine.
// The parent passes only durable identifiers and the currently held fence token.
func TestFencedRecovery812Child(t *testing.T) {
	if os.Getenv("SCAVIUM_RECOVERY_812_CHILD") != "1" {
		return
	}
	path, claim := os.Getenv("SCAVIUM_RECOVERY_812_DB"), os.Getenv("SCAVIUM_RECOVERY_812_CLAIM")
	generation, err := strconv.ParseInt(os.Getenv("SCAVIUM_RECOVERY_812_GEN"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	expiry, err := time.Parse(time.RFC3339Nano, os.Getenv("SCAVIUM_RECOVERY_812_EXP"))
	if err != nil {
		t.Fatal(err)
	}
	store, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var hash string
	if err := store.db.QueryRowContext(context.Background(), `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	token := ReconciliationFence{Generation: generation, Owner: os.Getenv("SCAVIUM_RECOVERY_812_OWNER"), ExpiresAt: expiry}
	err = store.InspectRecordAndResolveConfirmedFenced(context.Background(), rpc, claim, 3, token)
	if os.Getenv("SCAVIUM_RECOVERY_812_STALE") == "1" {
		if err == nil {
			t.Fatal("stale cross-process fence confirmed payout")
		}
		fmt.Println("RECOVERY812_STALE_REJECTED")
	} else {
		if err != nil {
			t.Fatalf("cross-process recovery failed: %v", err)
		}
		fmt.Println("RECOVERY812_CONFIRMED")
	}
	if rpc.sends != 0 {
		t.Fatal("recovery rebroadcast signed payout")
	}
}

// A separate process must be able to resume the durable signed journal, but
// the old generation must not confirm it after a successor has taken ownership.
func TestFencedRecovery812SubprocessRestartAndStaleOwner(t *testing.T) {
	store, claim := setupSendingRPC235(t)
	defer store.Close()
	ctx := context.Background()
	var path string
	if err := store.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	old, err := store.AcquireReconciliationFence(ctx, "old-812", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ReleaseReconciliationFence(ctx, *old); err != nil {
		t.Fatal(err)
	}
	current, err := store.AcquireReconciliationFence(ctx, "new-812", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	run := func(token ReconciliationFence, stale bool) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestFencedRecovery812Child$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_RECOVERY_812_CHILD=1", "SCAVIUM_RECOVERY_812_DB="+path, "SCAVIUM_RECOVERY_812_CLAIM="+claim, "SCAVIUM_RECOVERY_812_GEN="+strconv.FormatInt(token.Generation, 10), "SCAVIUM_RECOVERY_812_OWNER="+token.Owner, "SCAVIUM_RECOVERY_812_EXP="+token.ExpiresAt.Format(time.RFC3339Nano))
		marker := "RECOVERY812_CONFIRMED"
		if stale {
			cmd.Env = append(cmd.Env, "SCAVIUM_RECOVERY_812_STALE=1")
			marker = "RECOVERY812_STALE_REJECTED"
		}
		output, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(output), marker) {
			t.Fatalf("child marker %q missing (err=%v): %s", marker, err, output)
		}
	}
	run(*old, true)
	var status string
	if err := store.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("stale child changed request: status=%q err=%v", status, err)
	}
	run(*current, false)
	var proofs int
	if err := store.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("cross-process confirmation proofs=%d err=%v", proofs, err)
	}
	if err := store.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("cross-process status=%q err=%v", status, err)
	}
}
