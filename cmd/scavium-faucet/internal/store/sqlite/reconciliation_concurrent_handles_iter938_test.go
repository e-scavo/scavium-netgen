package sqlite

import (
	"context"
	"errors"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Independent SQLite connections simulate separate workers sharing one durable
// reconciliation fence. Only the current generation may finalize a payout.
func TestRecovery938IndependentConnectionsCompeteForFence(t *testing.T) {
	primary, claim := setupSendingRPC235(t)
	defer primary.Close()
	ctx := context.Background()
	var path, hash string
	if err := primary.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := primary.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	secondary, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer secondary.Close()
	start := make(chan struct{})
	var wg sync.WaitGroup
	type outcome struct {
		token *ReconciliationFence
		err   error
	}
	results := make([]outcome, 2)
	for i, store := range []*Store{primary, secondary} {
		wg.Add(1)
		go func(i int, store *Store) {
			defer wg.Done()
			<-start
			results[i].token, results[i].err = store.AcquireReconciliationFence(ctx, []string{"worker-938-a", "worker-938-b"}[i], time.Minute)
		}(i, store)
	}
	close(start)
	wg.Wait()
	winners := 0
	var winner *ReconciliationFence
	var winningStore *Store
	for i, result := range results {
		if result.err == nil {
			winners++
			winner = result.token
			winningStore = []*Store{primary, secondary}[i]
		}
	}
	if winners != 1 {
		t.Fatalf("expected exactly one fence owner, got %d: %+v", winners, results)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := winningStore.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *winner); err != nil {
		t.Fatalf("winner could not recover: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatalf("winner broadcast %d times", rpc.sends)
	}
	var status string
	if err := secondary.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("second connection status=%q err=%v", status, err)
	}
	var confirmations int
	if err := primary.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil || confirmations != 1 {
		t.Fatalf("confirmation count=%d err=%v", confirmations, err)
	}
	if err := secondary.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, ReconciliationFence{Owner: "worker-938-loser", Generation: winner.Generation}); err == nil {
		t.Fatal("accepted non-owner recovery")
	}
	if err := primary.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil || confirmations != 1 {
		t.Fatalf("duplicate proof count=%d err=%v", confirmations, err)
	}
	if err := winningStore.ReleaseReconciliationFence(ctx, *winner); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("release: %v", err)
	}
}

// A separate SQLite connection takes over after the first canonical receipt
// inspection. The old process must fail closed at the final write boundary.
func TestRecovery938CrossConnectionHandoverDuringRPC(t *testing.T) {
	primary, claim := setupSendingRPC235(t)
	defer primary.Close()
	ctx := context.Background()
	var path, hash string
	if err := primary.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := primary.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	secondary, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer secondary.Close()
	old, err := primary.AcquireReconciliationFence(ctx, "worker-938-old", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &handoverRPC937{reconciliationRPC86: &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}}
	var successor *ReconciliationFence
	rpc.onSecond = func() error {
		if err := secondary.ReleaseReconciliationFence(ctx, *old); err != nil {
			return err
		}
		var err error
		successor, err = secondary.AcquireReconciliationFence(ctx, "worker-938-new", time.Minute)
		return err
	}
	if err := primary.InspectRecordAndResolveConfirmedFenced(ctx, rpc, claim, 3, *old); err == nil {
		t.Fatal("stale owner confirmed payout after cross-connection handover")
	}
	if successor == nil || successor.Generation <= old.Generation {
		t.Fatalf("handover generation not advanced: old=%+v new=%+v", old, successor)
	}
	var status string
	if err := secondary.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status after stale attempt=%q err=%v", status, err)
	}
	var proofs int
	if err := secondary.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 0 {
		t.Fatalf("stale owner proofs=%d err=%v", proofs, err)
	}
	clean := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err := secondary.InspectRecordAndResolveConfirmedFenced(ctx, clean, claim, 3, *successor); err != nil {
		t.Fatalf("successor recovery: %v", err)
	}
	if clean.sends != 0 || rpc.sends != 0 {
		t.Fatalf("unexpected rebroadcast: old=%d new=%d", rpc.sends, clean.sends)
	}
	if err := primary.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("successor proofs=%d err=%v", proofs, err)
	}
}
