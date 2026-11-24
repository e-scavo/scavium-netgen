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

// Iter2188: this helper is an actual independent OS process, not merely a
// second connection within the same address space. Its only authority is the
// persisted SQLite lease, and it must not broadcast any transaction.
func TestReconciliationProcessHandoff2188Helper(t *testing.T) {
	if os.Getenv("SCAVIUM_2188_HELPER") != "1" {
		return
	}
	path := os.Getenv("SCAVIUM_2188_DB")
	owner := os.Getenv("SCAVIUM_2188_OWNER")
	generation := os.Getenv("SCAVIUM_2188_GENERATION")
	var gen int64
	if _, err := fmt.Sscan(generation, &gen); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	// The predecessor's expiry is fetched from durable storage rather than
	// inferred from wall-clock time or reconstructed with reduced precision.
	var expires string
	if err := s.db.QueryRowContext(ctx, `SELECT expires_at FROM reconciliation_fence WHERE id=1`).Scan(&expires); err != nil {
		t.Fatal(err)
	}
	expiry, err := time.Parse(time.RFC3339Nano, expires)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, ReconciliationFence{Owner: owner, Generation: gen, ExpiresAt: expiry}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AcquireReconciliationFence(ctx, "successor-process-2188", time.Minute); err != nil {
		t.Fatal(err)
	}
	fmt.Println("SCAVIUM_2188_HANDOFF_OK")
}

// Iter2188: an independent process takes over the persistent lease while the
// predecessor is blocked in receipt RPC. The predecessor must reject the
// successor and must not write a terminal payout proof.
func TestFencedBatch2188IndependentProcessHandoffDuringRPC(t *testing.T) {
	runIndependentProcessHandoff2188(t, false)
}

// Iter2189: even a provider that switches to the successor token must not
// let the predecessor inherit authority across a process boundary.
func TestFencedBatch2189IndependentProcessSuccessorTokenRejected(t *testing.T) {
	runIndependentProcessHandoff2188(t, true)
}

func runIndependentProcessHandoff2188(t *testing.T, successorProvider bool) {
	first, id := setupSendingRPC235(t)
	defer first.Close()
	ctx := context.Background()
	var path, hash string
	if err := first.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	initial, err := first.AcquireReconciliationFence(ctx, "first-process-2188", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	base := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	rpc := &takeoverReceipt1139{reconciliationRPC86: base, entered: make(chan struct{}, 1), release: make(chan struct{})}
	done := make(chan error, 1)
	live := *initial
	provider := func() ReconciliationFence { return live }
	// The provider is only changed after the receipt RPC is blocked and the
	// successor process has exited. Channel synchronization below establishes
	// the happens-before relationship for the provider's reads.
	replacement := make(chan ReconciliationFence, 1)
	go func() {
		if successorProvider {
			_, e := first.reconcileConfirmedSignedTransactionsWithToken2169(ctx, rpc, 3, func() ReconciliationFence {
				select {
				case updated := <-replacement:
					live = updated
				default:
				}
				return provider()
			}, 1)
			done <- e
		} else {
			_, e := first.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *initial, 1)
			done <- e
		}
	}()
	select {
	case <-rpc.entered:
	case <-time.After(5 * time.Second):
		close(rpc.release)
		t.Fatal("receipt RPC not entered")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestReconciliationProcessHandoff2188Helper$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_2188_HELPER=1", "SCAVIUM_2188_DB="+path, "SCAVIUM_2188_OWNER="+initial.Owner, fmt.Sprintf("SCAVIUM_2188_GENERATION=%d", initial.Generation))
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "SCAVIUM_2188_HANDOFF_OK") {
		close(rpc.release)
		t.Fatalf("successor process failed: %v: %s", err, output)
	}
	if successorProvider {
		var owner, expiryText string
		var generation int64
		if err := first.db.QueryRowContext(ctx, `SELECT owner,generation,expires_at FROM reconciliation_fence WHERE id=1`).Scan(&owner, &generation, &expiryText); err != nil {
			close(rpc.release)
			t.Fatal(err)
		}
		expiry, err := time.Parse(time.RFC3339Nano, expiryText)
		if err != nil {
			close(rpc.release)
			t.Fatal(err)
		}
		replacement <- ReconciliationFence{Owner: owner, Generation: generation, ExpiresAt: expiry}
	}
	close(rpc.release)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("predecessor accepted successor lease")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("predecessor stalled")
	}
	if base.sends != 0 {
		t.Fatal("predecessor broadcasted")
	}
	assertPendingWithoutProof320(t, first, id)
}
