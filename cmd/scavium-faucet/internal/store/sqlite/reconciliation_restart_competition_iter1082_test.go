package sqlite

import (
	"context"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter1082: after a real child process exits on a production write failure,
// multiple independently opened stores contend for the expired fence.
// Exactly one successor can reconcile; stale and losing tokens cannot resolve.
func TestFence1082ContendedRecoveryAfterProductionFault(t *testing.T) {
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
	admin, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	assertPendingWithoutProof320(t, admin, id)
	if _, err = admin.db.ExecContext(ctx, `DROP TRIGGER fault1081`); err != nil {
		t.Fatal(err)
	}
	if _, err = admin.db.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1`, time.Now().UTC().Add(-time.Second).Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	const n = 5
	stores := make([]*Store, n)
	for i := range stores {
		stores[i], err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer stores[i].Close()
	}
	type result struct {
		index int
		token *ReconciliationFence
		err   error
	}
	results := make(chan result, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range stores {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			token, err := stores[i].AcquireReconciliationFence(ctx, "successor-1082-"+string(rune('a'+i)), time.Minute)
			results <- result{i, token, err}
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	winners := 0
	winner := -1
	var token *ReconciliationFence
	for r := range results {
		if r.err == nil {
			winners++
			winner = r.index
			token = r.token
		}
	}
	if winners != 1 {
		t.Fatalf("expected one winner, got %d", winners)
	}
	var hash string
	if err = admin.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 110, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	if err = stores[winner].InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, *token); err != nil {
		t.Fatal(err)
	}
	assertSingleConfirmation1076(t, admin, id)
	if rpc.sends != 0 {
		t.Fatal("retransmission")
	}
	if err = admin.InspectRecordAndResolveConfirmedFenced(ctx, rpc, id, 3, ReconciliationFence{Generation: token.Generation - 1, Owner: "failed-writer-1081", ExpiresAt: time.Now().UTC().Add(-time.Second)}); err == nil {
		t.Fatal("stale authority resolved")
	}
	assertSingleConfirmation1076(t, admin, id)
}
