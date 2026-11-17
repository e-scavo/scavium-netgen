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

// Two independent SQLite connections must not both finalize the same signed
// attempt, even when both operators hold an identical (still-valid) token.
// This tests the atomic observation/proof/request transition rather than only
// the exclusivity of lease acquisition.
func TestFencedRecovery811TwoHandlesExactlyOneConfirmation(t *testing.T) {
	first, claim := setupSendingRPC235(t)
	defer first.Close()
	ctx := context.Background()
	var path string
	if err := first.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	token, err := first.AcquireReconciliationFence(ctx, "two-handles-811", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var hash string
	if err := first.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	makeRPC := func() *reconciliationRPC86 {
		return &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	}
	rpcs := [2]*reconciliationRPC86{makeRPC(), makeRPC()}
	stores := [2]*Store{first, second}
	errs := make([]error, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			runCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()
			errs[i] = stores[i].InspectRecordAndResolveConfirmedFenced(runCtx, rpcs[i], claim, 3, *token)
		}(i)
	}
	close(start)
	wg.Wait()
	successes := 0
	for i, err := range errs {
		if err == nil {
			successes++
		}
		if rpcs[i].sends != 0 {
			t.Fatalf("handle %d rebroadcast payout", i)
		}
	}
	if successes > 1 {
		t.Fatalf("two concurrent recoveries both succeeded: %v", errs)
	}
	// If both lost a race to a newer observation, the operator can safely
	// retry the same durable signed attempt; no transaction is rebroadcast.
	if successes == 0 {
		retry := makeRPC()
		if err := first.InspectRecordAndResolveConfirmedFenced(ctx, retry, claim, 3, *token); err != nil {
			t.Fatalf("safe recovery retry failed after concurrent observations: %v (first attempts: %v)", err, errs)
		}
		if retry.sends != 0 {
			t.Fatal("recovery retry rebroadcast payout")
		}
	}
	var status string
	if err := first.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status=%q err=%v", status, err)
	}
	var proofs int
	if err := second.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&proofs); err != nil || proofs != 1 {
		t.Fatalf("proofs=%d err=%v", proofs, err)
	}
}
