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

// The child records a canonical observation and exits without resolving it or
// releasing its lease. The parent is a separate process with a new DB handle.
func TestFence1074ObservationCrashChild(t *testing.T) {
	if os.Getenv("SCAVIUM_1074_CHILD") != "yes" {
		return
	}
	path, id := os.Getenv("SCAVIUM_1074_DB"), os.Getenv("SCAVIUM_1074_CLAIM")
	if path == "" || id == "" {
		t.Fatal("missing child arguments")
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "crashed-observer-1074", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	observed, oid, err := s.inspectAndRecordSendingObservationWithID(ctx, rpc, id, 3, *token)
	if err != nil {
		t.Fatal(err)
	}
	if !observed.Chain.Confirmed || oid <= 0 {
		t.Fatal("observation not persisted")
	}
	fmt.Printf("FENCE1074_OBSERVED:%d:%d\n", token.Generation, oid)
}

func runFence1074Crash(t *testing.T, path, id string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestFence1074ObservationCrashChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1074_CHILD=yes", "SCAVIUM_1074_DB="+path, "SCAVIUM_1074_CLAIM="+id)
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "FENCE1074_OBSERVED:") {
		t.Fatalf("crash observation child: %v %s", err, output)
	}
}

func TestFence1074CrashAfterObservationRequiresSuccessorReinspection(t *testing.T) {
	old, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path string
	if err := old.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	old.Close()
	runFence1074Crash(t, path, id)
	successorDB, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successorDB.Close()
	var observations int
	if err := successorDB.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil {
		t.Fatal(err)
	}
	if observations < 1 {
		t.Fatal("child observation not durable")
	}
	assertPendingWithoutProof320(t, successorDB, id)
	if _, err := successorDB.AcquireReconciliationFence(ctx, "successor-1074", time.Minute); err == nil {
		t.Fatal("took over unexpired crashed lease")
	}
	if _, err := successorDB.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	token, err := successorDB.AcquireReconciliationFence(ctx, "successor-1074", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := successorDB.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := successorDB.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := successorDB.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	var proofs int
	if err := successorDB.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
	if rpc.sends != 0 {
		t.Fatal("successor retransmitted payment")
	}
}
