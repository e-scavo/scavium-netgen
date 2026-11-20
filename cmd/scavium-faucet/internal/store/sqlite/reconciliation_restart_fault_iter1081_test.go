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

// Iter1081: exercise the first product-state write in the real fenced
// resolution transaction across a process boundary, not a surrogate tx.
func TestFence1081Child(t *testing.T) {
	if os.Getenv("SCAVIUM_1081_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1081_DB"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "failed-writer-1081", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	id := os.Getenv("SCAVIUM_1081_CLAIM")
	var hash string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fault1081 BEFORE UPDATE OF status ON requests WHEN NEW.status='confirmed' BEGIN SELECT RAISE(ABORT,'fault1081 request'); END`); err != nil {
		t.Fatal(err)
	}
	if err = s.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err == nil || !strings.Contains(err.Error(), "fault1081") {
		t.Fatalf("expected fault: %v", err)
	}
	os.Stdout.WriteString("FENCE1081_PRODUCT_WRITE_ABORTED\n")
	_ = os.Stdout.Sync()
	os.Exit(0)
}

func TestFence1081RestartAfterFirstProductionWriteFault(t *testing.T) {
	seed, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	seed.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestFence1081Child$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1081_CHILD=yes", "SCAVIUM_1081_DB="+path, "SCAVIUM_1081_CLAIM="+id)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "FENCE1081_PRODUCT_WRITE_ABORTED") {
		t.Fatalf("child: %v %s", err, out)
	}
	next, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	assertPendingWithoutProof320(t, next, id)
	var count int
	if err = next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("transaction count %d: %v", count, err)
	}
	if err = next.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("resolved count %d: %v", count, err)
	}
	if _, err = next.AcquireReconciliationFence(ctx, "early-1081", time.Minute); err == nil {
		t.Fatal("stole live lease")
	}
	if _, err = next.db.ExecContext(ctx, `DROP TRIGGER fault1081`); err != nil {
		t.Fatal(err)
	}
	if _, err = next.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := next.AcquireReconciliationFence(ctx, "successor-1081", time.Minute)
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
		t.Fatal("retransmission")
	}
}
