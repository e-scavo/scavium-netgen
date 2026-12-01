package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type cancellingReceipt5234 struct {
	*reconciliationRPC86
	cancel context.CancelFunc
	calls  int
	at     int
}

func (r *cancellingReceipt5234) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.calls++
	if r.calls == r.at {
		r.cancel()
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}

// A cancellation at any RPC boundary must not produce a durable payout; a
// subsequent operator can recover from the existing signed journal, never send.
func TestFencedRecoveryCancellation5234(t *testing.T) {
	for _, at := range []int{1, 2, 3} {
		t.Run(string(rune('0'+at)), func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			var hash string
			if err := s.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			base := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: 1, GasUsed: 21000}}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			fence, err := s.AcquireReconciliationFence(ctx, "cancel-5234", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &cancellingReceipt5234{reconciliationRPC86: base, cancel: cancel, at: at}
			summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
			if !errors.Is(err, context.Canceled) || summary.Resolved != 0 || rpc.calls != at {
				t.Fatalf("summary=%+v err=%v calls=%d", summary, err, rpc.calls)
			}
			var status string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("canceled recovery changed claim to %s", status)
			}
			var unresolved int
			if err := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&unresolved); err != nil {
				t.Fatal(err)
			}
			if unresolved != 1 {
				t.Fatalf("canceled recovery lost signed journal: %d", unresolved)
			}
			if err := s.ReleaseReconciliationFence(context.Background(), *fence); err != nil {
				t.Fatal(err)
			}
			successor, err := s.AcquireReconciliationFence(context.Background(), "successor-5234", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			recovered, err := s.ReconcileConfirmedSignedTransactionsFenced(context.Background(), base, 3, *successor, 1)
			if err != nil || recovered.Resolved != 1 || base.sends != 0 {
				t.Fatalf("recovered=%+v err=%v sends=%d", recovered, err, base.sends)
			}
		})
	}
}
