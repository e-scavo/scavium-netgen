package chain

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestWatcher684ChangedReceiptEventEvidenceRemainsPending(t *testing.T) {
	hash := common.HexToHash("0x6841")
	cases := []struct {
		name   string
		mutate func(*types.Receipt)
	}{
		{"bloom", func(r *types.Receipt) { r.Bloom[0] = 1 }},
		{"log-address", func(r *types.Receipt) { r.Logs[0].Address = common.HexToAddress("0x1234") }},
		{"log-topic", func(r *types.Receipt) { r.Logs[0].Topics[0] = common.HexToHash("0xbeef") }},
		{"log-data", func(r *types.Receipt) { r.Logs[0].Data[0] = 0xff }},
		{"log-index", func(r *types.Receipt) { r.Logs[0].Index = 9 }},
		{"log-removed", func(r *types.Receipt) { r.Logs[0].Removed = true }},
		{"log-count", func(r *types.Receipt) { r.Logs = nil }},
		{"nil-log", func(r *types.Receipt) { r.Logs[0] = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			first := successReceipt(90, 21000)
			first.Logs = []*types.Log{{Address: common.HexToAddress("0x1"), Topics: []common.Hash{common.HexToHash("0x2")}, Data: []byte{1, 2}}}
			rpcBase := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
			normalized, err := rpcBase.TransactionReceipt(context.Background(), hash)
			if err != nil {
				t.Fatal(err)
			}
			second := *normalized
			second.Logs = []*types.Log{{Address: first.Logs[0].Address, Topics: append([]common.Hash(nil), first.Logs[0].Topics...), Data: append([]byte(nil), first.Logs[0].Data...)}}
			tc.mutate(&second)
			store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c684", TxHash: hash}}}
			rpc := &recheckMalformed678{fakeChainForWatcher: rpcBase, second: &second}
			if err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil && tc.name != "log-removed" && tc.name != "nil-log" {
				t.Fatalf("changed event evidence should remain pending: %v", err)
			}
			if len(store.confirmed) != 0 || len(store.failed) != 0 {
				t.Fatal("changed event evidence finalized payout")
			}
		})
	}
}

func TestWatcher684StableReceiptEventEvidenceConfirms(t *testing.T) {
	hash := common.HexToHash("0x6842")
	first := successReceipt(90, 21000)
	first.Logs = []*types.Log{{Address: common.HexToAddress("0x1"), Topics: []common.Hash{common.HexToHash("0x2")}, Data: []byte{1, 2}}}
	base := &fakeChainForWatcher{blockNum: 100, receipts: map[common.Hash]*types.Receipt{hash: first}}
	normalized, err := base.TransactionReceipt(context.Background(), hash)
	if err != nil {
		t.Fatal(err)
	}
	second := *normalized
	second.Logs = []*types.Log{{Address: first.Logs[0].Address, Topics: append([]common.Hash(nil), first.Logs[0].Topics...), Data: append([]byte(nil), first.Logs[0].Data...)}}
	store := &fakeWatcherStore{pending: []domain.PendingTx{{ClaimID: "c684", TxHash: hash}}}
	rpc := &recheckMalformed678{fakeChainForWatcher: base, second: &second}
	if err := NewWatcher(store, rpc, WatcherConfig{BatchSize: 1, MinConfirmations: 1}, nil).watchReceipts(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(store.confirmed) != 1 || len(store.failed) != 0 {
		t.Fatal("stable event evidence should confirm")
	}
}

func TestWatcher684ReceiptLogComparatorRejectsNilEntries(t *testing.T) {
	a := &types.Receipt{Logs: []*types.Log{nil}}
	b := &types.Receipt{Logs: []*types.Log{nil}}
	if sameReceiptLogs684(a, b) {
		t.Fatal("nil log entry must not count as valid evidence")
	}
	if !sameReceiptLogs684(&types.Receipt{}, &types.Receipt{Logs: []*types.Log{}}) {
		t.Fatal("nil and empty log lists should be equivalent")
	}
}
