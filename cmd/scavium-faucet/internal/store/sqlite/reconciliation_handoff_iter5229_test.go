package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"testing"
	"time"
)

type recoveryHandoff5229 struct {
	*reconciliationRPC86
	calls, at int
	handoff   func()
}

func (r *recoveryHandoff5229) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	r.calls++
	if r.calls == r.at {
		r.handoff()
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, h)
}

func TestFencedRecoveryHandoff5229(t *testing.T) {
	for _, at := range []int{1, 2, 3} {
		t.Run(string(rune('0'+at)), func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			ctx := context.Background()
			var path string
			var seq int
			var name string
			if err := s.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
				t.Fatal(err)
			}
			other, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			fence, err := s.AcquireReconciliationFence(ctx, "old-5229", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			var hash string
			if err = s.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			base := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: 1, GasUsed: 21000}}
			var successor *ReconciliationFence
			rpc := &recoveryHandoff5229{reconciliationRPC86: base, at: at, handoff: func() {
				if e := other.ReleaseReconciliationFence(ctx, *fence); e != nil {
					t.Fatal(e)
				}
				successor, err = other.AcquireReconciliationFence(ctx, "new-5229", time.Minute)
				if err != nil {
					t.Fatal(err)
				}
			}}
			summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
			if err == nil || summary.Resolved != 0 || successor == nil {
				t.Fatalf("old summary=%+v err=%v calls=%d", summary, err, rpc.calls)
			}
			summary, err = other.ReconcileConfirmedSignedTransactionsFenced(ctx, base, 3, *successor, 1)
			if err != nil || summary.Resolved != 1 || base.sends != 0 {
				t.Fatalf("successor summary=%+v err=%v sends=%d", summary, err, base.sends)
			}
		})
	}
}
