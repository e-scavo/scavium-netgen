package sqlite

import (
	"context"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The subprocess fails inside the actual fenced resolution and exits without
// releasing its lease. A fresh process must recover the still-unresolved
// signed payment; a committed observation is not a committed confirmation.
func TestFence1080InjectedResolutionFailureChild(t *testing.T) {
	if os.Getenv("SCAVIUM_1080_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1080_DB"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "failed-writer-1080", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	id := os.Getenv("SCAVIUM_1080_CLAIM")
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fault1080 BEFORE UPDATE OF resolved_at ON signed_transaction_attempts BEGIN SELECT RAISE(ABORT,'fault1080 journal'); END`); err != nil {
		t.Fatal(err)
	}
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err == nil || !strings.Contains(err.Error(), "fault1080") {
		t.Fatalf("expected failure: %v", err)
	}
	os.Stdout.WriteString("FENCE1080_FAILED_INSIDE_PRODUCTION_RESOLUTION\n")
	os.Stdout.Sync()
	os.Exit(0)
}

func TestFence1080RestartAfterProductionResolutionFault(t *testing.T) {
	seed, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	seed.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestFence1080InjectedResolutionFailureChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1080_CHILD=yes", "SCAVIUM_1080_DB="+path, "SCAVIUM_1080_CLAIM="+id)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "FENCE1080_FAILED_INSIDE_PRODUCTION_RESOLUTION") {
		t.Fatalf("child: %v %s", err, output)
	}
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	assertPendingWithoutProof320(t, next, id)
	var resolved, txCount, observations int
	if err = next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&resolved); err != nil || resolved != 0 {
		t.Fatalf("resolved=%d err=%v", resolved, err)
	}
	if err = next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&txCount); err != nil || txCount != 0 {
		t.Fatalf("txCount=%d err=%v", txCount, err)
	}
	if err = next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil || observations == 0 {
		t.Fatalf("observations=%d err=%v", observations, err)
	}
	if _, err = next.AcquireReconciliationFence(ctx, "successor-1080", time.Minute); err == nil {
		t.Fatal("stole unexpired lease")
	}
	if _, err = next.db.ExecContext(ctx, `DROP TRIGGER fault1080`); err != nil {
		t.Fatal(err)
	}
	if _, err = next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := next.AcquireReconciliationFence(ctx, "successor-1080", time.Minute)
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
		t.Fatal("payment retransmitted")
	}
}
