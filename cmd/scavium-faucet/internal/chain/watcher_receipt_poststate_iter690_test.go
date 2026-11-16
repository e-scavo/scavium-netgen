package chain

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iteration 688: the post-state root is execution evidence and must not change
// between the two canonical receipt observations, even if every other field
// remains unchanged.
func TestWatcher690AliasedPostStateMutationRemainsPending(t *testing.T) {
	hash := common.HexToHash("0x6901")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c690", TxHash: hash}}}
	receipt := receiptAliasFixture687(hash)
	receipt.PostState = []byte{1, 2, 3, 4}
	client := &aliasedReceiptClient687{
		fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100},
		receipt:             receipt,
		mutate:              func(r *types.Receipt) { r.PostState[0] = 9 },
	}
	if err := NewWatcher(store, client, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	if client.calls != 2 || len(store.confirmed) != 0 || len(store.failed) != 0 {
		t.Fatal("mutated post-state finalized a claim or skipped recheck")
	}
}

// Iteration 689: nil/empty post-state is semantically equivalent, but an actual
// changed root must fail comparison, including nil vs nonempty.
func TestWatcher690PostStateComparison(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first, second []byte
		want          bool
	}{
		{"identical", []byte{1, 2}, []byte{1, 2}, true},
		{"changed", []byte{1, 2}, []byte{1, 3}, false},
		{"missing", []byte{1}, nil, false},
		{"nil-empty", nil, []byte{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := &types.Receipt{PostState: tc.first}, &types.Receipt{PostState: tc.second}
			if got := sameReceiptMetadata681(a, b); got != tc.want {
				t.Fatalf("sameReceiptMetadata681 = %v, want %v", got, tc.want)
			}
		})
	}
}

// Iteration 690: unchanged post-state on a reused RPC pointer must still allow
// a terminal transition when the rest of the canonical evidence is stable.
func TestWatcher690StableAliasedPostStateCanConfirm(t *testing.T) {
	hash := common.HexToHash("0x6902")
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c690", TxHash: hash}}}
	receipt := receiptAliasFixture687(hash)
	receipt.PostState = []byte{7, 8, 9}
	client := &aliasedReceiptClient687{fakeChainForWatcher: &fakeChainForWatcher{blockNum: 100}, receipt: receipt}
	if err := NewWatcher(store, client, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.confirmed) != 1 || len(store.failed) != 0 {
		t.Fatal("stable post-state evidence was not confirmed")
	}
}
