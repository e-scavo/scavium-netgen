package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// blockedReceipt1137 allows a second SQLite connection to contend with an
// operator while the first operator is waiting on a chain RPC.
type blockedReceipt1137 struct {
	*reconciliationRPC86
	entered chan struct{}
	release chan struct{}
}

func (c *blockedReceipt1137) TransactionReceipt(ctx context.Context, _ common.Hash) (*types.Receipt, error) {
	select {
	case c.entered <- struct{}{}:
	default:
	}
	select {
	case <-c.release:
		return nil, ethereum.NotFound
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func TestFence1137ConcurrentConnectionCannotStealActiveBatch(t *testing.T) {
	first, id := setupSendingRPC235(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	rpc := &blockedReceipt1137{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 110}, entered: make(chan struct{}, 1), release: make(chan struct{})}
	type outcome struct {
		summary FencedRecoveryBatchSummary
		err     error
	}
	done := make(chan outcome, 1)
	go func() {
		s, e := first.ReconcileConfirmedSignedTransactionsRenewing348(context.Background(), rpc, 3, "active-1137", 3*time.Second, 1)
		done <- outcome{s, e}
	}()
	select {
	case <-rpc.entered:
	case <-time.After(8 * time.Second):
		close(rpc.release)
		t.Fatal("operator did not reach receipt RPC")
	}
	if _, err := second.AcquireReconciliationFence(context.Background(), "contender-1137", time.Second); err == nil {
		close(rpc.release)
		t.Fatal("second connection stole live lease")
	}
	close(rpc.release)
	select {
	case result := <-done:
		if result.err != nil || result.summary.Unresolved != 1 || result.summary.Resolved != 0 {
			t.Fatalf("batch result %+v: %v", result.summary, result.err)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("batch did not finish")
	}
	assertPendingWithoutProof320(t, second, id)
	token, err := second.AcquireReconciliationFence(context.Background(), "successor-1137", 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected payout broadcast")
	}
}

func TestFence1138CancellationReleasesLeaseAcrossConnections(t *testing.T) {
	first, id := setupSendingRPC235(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &blockedReceipt1137{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 110}, entered: make(chan struct{}, 1), release: make(chan struct{})}
	done := make(chan error, 1)
	go func() {
		_, e := first.ReconcileConfirmedSignedTransactionsRenewing348(ctx, rpc, 3, "cancel-1138", 3*time.Second, 1)
		done <- e
	}()
	select {
	case <-rpc.entered:
	case <-time.After(8 * time.Second):
		cancel()
		t.Fatal("operator did not reach receipt RPC")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("cancelled operator did not finish")
	}
	assertPendingWithoutProof320(t, second, id)
	token, err := second.AcquireReconciliationFence(context.Background(), "successor-1138", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := second.ReleaseReconciliationFence(context.Background(), *token); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected payout broadcast")
	}
}

// Iter1139: a lease takeover while a receipt RPC is in flight must not let
// the original operator commit the receipt, even if RPC returns success.
type takeoverReceipt1139 struct {
	*reconciliationRPC86
	entered chan struct{}
	release chan struct{}
}

func (c *takeoverReceipt1139) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	select {
	case c.entered <- struct{}{}:
	default:
	}
	select {
	case <-c.release:
		return c.reconciliationRPC86.TransactionReceipt(ctx, hash)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func TestFence1139TakeoverDuringReceiptCannotCommit(t *testing.T) {
	first, id := setupSendingRPC235(t)
	defer first.Close()
	var path, hash string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	header := &types.Header{Number: big.NewInt(100)}
	base := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	rpc := &takeoverReceipt1139{reconciliationRPC86: base, entered: make(chan struct{}, 1), release: make(chan struct{})}
	token, err := first.AcquireReconciliationFence(context.Background(), "operator-1139", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, e := first.ReconcileConfirmedSignedTransactionsFenced(context.Background(), rpc, 3, *token, 1)
		done <- e
	}()
	select {
	case <-rpc.entered:
	case <-time.After(8 * time.Second):
		close(rpc.release)
		t.Fatal("operator did not reach receipt RPC")
	}
	if _, err := second.db.Exec(`UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		close(rpc.release)
		t.Fatal(err)
	}
	successor, err := second.AcquireReconciliationFence(context.Background(), "successor-1139", time.Minute)
	if err != nil {
		close(rpc.release)
		t.Fatal(err)
	}
	close(rpc.release)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("stale operator committed after takeover")
		}
	case <-time.After(8 * time.Second):
		t.Fatal("stale operator did not finish")
	}
	assertPendingWithoutProof320(t, second, id)
	summary, err := second.ReconcileConfirmedSignedTransactionsFenced(context.Background(), base, 3, *successor, 1)
	if err != nil || summary.Resolved != 1 {
		t.Fatalf("successor summary=%+v err=%v", summary, err)
	}
	assertSingleConfirmation1076(t, second, id)
	if base.sends != 0 {
		t.Fatal("unexpected payout broadcast")
	}
}
