package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter5157: the actual fenced resolution, not merely its read-only diagnostic,
// must survive a complete process handoff. No process may rebroadcast a payout.
func TestRecovery5157FencedResolutionChild(t *testing.T) {
	if os.Getenv("SCAVIUM_5157_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_5157_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	id := os.Getenv("SCAVIUM_5157_CLAIM")
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if os.Getenv("SCAVIUM_5157_MODE") == "wrong-chain" {
		rpc.chainID = 1
	}
	summary, err := s.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "process-5157-"+os.Getenv("SCAVIUM_5157_MODE"), time.Minute, 1)
	switch os.Getenv("SCAVIUM_5157_MODE") {
	case "wrong-chain":
		if err == nil || summary.Resolved != 0 {
			t.Fatalf("wrong network resolved: %+v %v", summary, err)
		}
	case "confirm":
		if err != nil || summary.Resolved != 1 {
			t.Fatalf("independent process failed confirmation: %+v %v", summary, err)
		}
	case "replay":
		if err != nil || summary.Resolved != 0 || summary.Inspected != 0 {
			t.Fatalf("replay not idempotent: %+v %v", summary, err)
		}
	default:
		t.Fatal("invalid child mode")
	}
	if rpc.sends != 0 {
		t.Fatalf("recovery broadcast %d transactions", rpc.sends)
	}
}

func TestRecovery5158FencedResolutionAcrossThreeProcesses(t *testing.T) {
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"wrong-chain", "confirm", "replay"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRecovery5157FencedResolutionChild$")
		cmd.Env = append(os.Environ(), "SCAVIUM_5157_CHILD=1", "SCAVIUM_5157_DB="+path, "SCAVIUM_5157_CLAIM="+id, "SCAVIUM_5157_MODE="+mode)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v: %s", mode, err, out)
		}
		reopened, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		var status string
		if err := reopened.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		expected := "sending"
		if mode != "wrong-chain" {
			expected = "confirmed"
		}
		if status != expected {
			t.Fatalf("%s: status=%q expected=%q", mode, status, expected)
		}
		var unresolved, observations int
		if err := reopened.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
			t.Fatal(err)
		}
		if err := reopened.db.QueryRow(`SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil {
			t.Fatal(err)
		}
		wantUnresolved, wantObservations := 0, 1
		if mode == "wrong-chain" {
			wantUnresolved, wantObservations = 1, 0
		}
		if unresolved != wantUnresolved || observations != wantObservations {
			t.Fatal(fmt.Sprintf("%s: unresolved=%d observations=%d, want %d/%d", mode, unresolved, observations, wantUnresolved, wantObservations))
		}
		if err := reopened.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
