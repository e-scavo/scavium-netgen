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

// Iter1862: even callers sharing the current valid fencing token must not
// commit two independent confirmation proofs for the same signed payout.
func TestIter1862ConcurrentSuccessorConfirmationSingleCommit(t *testing.T) {
	seed, claim := setupSendingRPC235(t)
	ctx := context.Background()
	var path, hash string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := seed.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	token, err := seed.AcquireReconciliationFence(ctx, "successor-1862", 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.ReleaseReconciliationFence(context.Background(), *token)
	header := &types.Header{Number: big.NewInt(100)}
	newRPC := func() *reconciliationRPC86 {
		return &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	}
	stores := []*Store{seed, second}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, store := range stores {
		wg.Add(1)
		go func(s *Store) {
			defer wg.Done()
			<-start
			results <- s.InspectRecordAndResolveConfirmedFenced(ctx, newRPC(), claim, 3, *token)
		}(store)
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly one successful commit; got %d", success)
	}
	assertSingleConfirmation1076(t, seed, claim)
	var journal int
	if err := seed.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&journal); err != nil || journal != 1 {
		t.Fatalf("journal count=%d err=%v", journal, err)
	}
}
