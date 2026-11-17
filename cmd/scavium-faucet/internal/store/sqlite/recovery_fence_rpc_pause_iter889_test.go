package sqlite

import (
	"context"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// pausedReceiptRPC889 stops the first receipt read at a deterministic RPC
// boundary, allowing another SQLite handle to replace the recovery owner.
type pausedReceiptRPC889 struct {
	*reconciliationRPC86
	entered chan struct{}
	resume  chan struct{}
	once    sync.Once
}

func (c *pausedReceiptRPC889) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	var wait bool
	c.once.Do(func() { wait = true; close(c.entered) })
	if wait {
		select {
		case <-c.resume:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return c.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

// A canonical receipt observed by an obsolete owner must not be sufficient
// to finalize a payout after the fence has been transferred to another owner.
func TestRecovery889FenceTransferDuringBlockedRPCFailsClosed(t *testing.T) {
	ctx := context.Background()
	first, claim := setupSendingRPC235(t)
	defer first.Close()
	var path, hash string
	if err := first.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	old, err := first.AcquireReconciliationFence(ctx, "paused-owner-889", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &pausedReceiptRPC889{
		reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}},
		entered:             make(chan struct{}, 1), resume: make(chan struct{}),
	}
	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- first.InspectRecordAndResolveConfirmedFenced(runCtx, rpc, claim, 3, *old) }()
	select {
	case <-rpc.entered:
	case <-runCtx.Done():
		t.Fatal("RPC boundary not reached", runCtx.Err())
	}
	if err := first.ReleaseReconciliationFence(ctx, *old); err != nil {
		t.Fatal(err)
	}
	newer, err := second.AcquireReconciliationFence(ctx, "new-owner-889", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer second.ReleaseReconciliationFence(context.Background(), *newer)
	close(rpc.resume)
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("obsolete recovery owner finalized payout")
		}
	case <-runCtx.Done():
		// A SQLite operation may still be unwinding after cancellation.
		// Give the worker a bounded opportunity to return, then report the
		// real deadlock rather than assuming context cancellation is instant.
		select {
		case err := <-done:
			if err == nil {
				t.Fatal("obsolete recovery owner finalized payout")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("stale recovery did not return after cancellation", runCtx.Err())
		}
	}
	assertPendingWithoutProof320(t, second, claim)
	if rpc.sends != 0 {
		t.Fatal("recovery rebroadcast signed payout")
	}
}

// Cancellation at the RPC boundary must not turn an indeterminate receipt
// lookup into a successful recovery or erase the durable signed attempt.
func TestRecovery889CancellationDuringBlockedRPCPreservesJournal(t *testing.T) {
	ctx := context.Background()
	store, claim := setupSendingRPC235(t)
	defer store.Close()
	token, err := store.AcquireReconciliationFence(ctx, "cancelled-owner-889", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer store.ReleaseReconciliationFence(context.Background(), *token)
	rpc := &pausedReceiptRPC889{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 105}, entered: make(chan struct{}, 1), resume: make(chan struct{})}
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- store.InspectRecordAndResolveConfirmedFenced(runCtx, rpc, claim, 3, *token) }()
	select {
	case <-rpc.entered:
	case <-time.After(5 * time.Second):
		cancel()
		t.Fatal("RPC boundary not reached")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancelled RPC inspection succeeded")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled RPC inspection did not return")
	}
	assertPendingWithoutProof320(t, store, claim)
	if rpc.sends != 0 {
		t.Fatal("cancelled recovery rebroadcast payout")
	}
}
