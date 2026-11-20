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

// Two workers with independently opened SQLite connections and the SAME
// valid fencing token must never both commit a terminal signed resolution.
func TestFence1083ParallelSameGenerationResolution(t *testing.T) {
	seed, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path, hash string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := seed.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	token, err := seed.AcquireReconciliationFence(ctx, "shared-generation-1083", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	defer seed.Close()
	const n = 2
	stores := make([]*Store, n)
	for i := range stores {
		stores[i], err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer stores[i].Close()
	}
	errs := make(chan error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range stores {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			header := &types.Header{Number: big.NewInt(100)}
			rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
			err := stores[i].InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token)
			if rpc.sends != 0 {
				errs <- context.Canceled
				return
			}
			errs <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	successes := 0
	for err := range errs {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected exactly one successful terminal resolution, got %d", successes)
	}
	assertSingleConfirmation1076(t, seed, id)
}
