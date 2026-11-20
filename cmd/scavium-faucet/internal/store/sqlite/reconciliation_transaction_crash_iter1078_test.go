package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The subprocess terminates with a live write transaction. SQLite must roll
// back its uncommitted state before a successor can reconcile the payment.
func TestFence1078CrashInsideUncommittedResolutionChild(t *testing.T) {
	if os.Getenv("SCAVIUM_1078_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1078_DB"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "crashed-writer-1078", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	id := os.Getenv("SCAVIUM_1078_CLAIM")
	if _, err = tx.ExecContext(ctx, `UPDATE requests SET status='confirmed' WHERE id=? AND status='sending'`, id); err != nil {
		t.Fatal(err)
	}
	var status string
	if err = tx.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("uncommitted status %q: %v", status, err)
	}
	fmt.Printf("FENCE1078_UNCOMMITTED:%d\n", token.Generation)
	os.Stdout.Sync()
	os.Exit(0) // intentionally no Commit, Rollback or Close
}

func TestFence1078ProcessCrashRollsBackPartialResolution(t *testing.T) {
	old, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := old.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	old.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestFence1078CrashInsideUncommittedResolutionChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1078_CHILD=yes", "SCAVIUM_1078_DB="+path, "SCAVIUM_1078_CLAIM="+id)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "FENCE1078_UNCOMMITTED:") {
		t.Fatalf("child: %v %s", err, output)
	}
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	assertPendingWithoutProof320(t, next, id)
	if _, err = next.AcquireReconciliationFence(ctx, "successor-1078", time.Minute); err == nil {
		t.Fatal("unexpired crashed lease acquired")
	}
	if _, err = next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := next.AcquireReconciliationFence(ctx, "successor-1078", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err = next.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = next.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err != nil {
		t.Fatal(err)
	}
	assertSingleConfirmation1076(t, next, id)
	if rpc.sends != 0 {
		t.Fatal("retransmitted payment")
	}
}
