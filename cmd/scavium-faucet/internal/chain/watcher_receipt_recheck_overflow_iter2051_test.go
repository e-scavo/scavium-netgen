package chain

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2051: the second RPC read is independently untrusted. A safe first
// receipt must not authorize persistence when the recheck exceeds the SQLite
// writer's signed integer range, even with matching block/hash metadata.
func TestWatcher2051RecheckGasOverflowFailsClosed(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		hash := common.HexToHash("0x2051")
		first := successReceipt(90, 21000)
		first.Status = status
		base := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
		normalized, err := base.TransactionReceipt(context.Background(), hash)
		if err != nil {
			t.Fatal(err)
		}
		second := *normalized
		second.GasUsed = uint64(math.MaxInt64) + 1
		store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c2051", TxHash: hash}}}
		rpc := &recheckMalformed678{fakeChainForWatcher: base, second: &second}
		err = NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background())
		if err == nil || !strings.Contains(err.Error(), "gas used exceeds") {
			t.Fatalf("expected recheck overflow rejection, got %v", err)
		}
		if len(store.confirmed) != 0 || len(store.failed) != 0 {
			t.Fatal("overflow recheck finalized payout")
		}
	}
}

// Iter2052: the maximum signed value remains valid; the guard is a range
// check, not a blanket rejection of high gas metadata.
func TestWatcher2052ReceiptSignedBounds(t *testing.T) {
	for _, r := range []*types.Receipt{
		{Status: types.ReceiptStatusSuccessful, GasUsed: math.MaxInt64},
		{Status: types.ReceiptStatusFailed, GasUsed: math.MaxInt64},
	} {
		if err := validateReceiptEvidence676(r, "boundary"); err != nil {
			t.Fatalf("signed maximum rejected: %v", err)
		}
		r.GasUsed = uint64(math.MaxInt64) + 1
		if err := validateReceiptEvidence676(r, "boundary"); err == nil {
			t.Fatal("unsigned overflow accepted")
		}
	}
}
