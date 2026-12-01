package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// A late RPC failure in either the precommit barrier or the immediate
// per-claim reinspection must preserve the durable journal for recovery.
type batchBarrierRPC5195 struct {
	reconciliationRPC86
	receipts      map[common.Hash]*types.Receipt
	reads, failAt int
}

func (r *batchBarrierRPC5195) TransactionReceipt(_ context.Context, hash common.Hash) (*types.Receipt, error) {
	r.reads++
	if r.reads == r.failAt {
		return nil, errors.New("late candidate RPC outage")
	}
	receipt, ok := r.receipts[hash]
	if !ok {
		return nil, fmt.Errorf("unknown receipt %s", hash)
	}
	return receipt, nil
}
func TestReconciliation5195LateRPCFailurePreservesJournal(t *testing.T) {
	for _, failAt := range []int{4, 5} {
		t.Run(fmt.Sprintf("failure-read-%d", failAt), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			header := &types.Header{Number: big.NewInt(100)}
			rpc := &batchBarrierRPC5195{reconciliationRPC86: reconciliationRPC86{chainID: 31337, height: 103, header: header}, receipts: make(map[common.Hash]*types.Receipt), failAt: failAt}
			for i := 0; i < 1; i++ {
				key, err := crypto.GenerateKey()
				if err != nil {
					t.Fatal(err)
				}
				tx := signedReconciliationTestTx(t, key)
				payload, err := tx.MarshalBinary()
				if err != nil {
					t.Fatal(err)
				}
				id := fmt.Sprintf("batch-5195-%d", i)
				sender := crypto.PubkeyToAddress(key.PublicKey)
				if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
					t.Fatal(err)
				}
				if err = s.PrepareSignedTransaction(ctx, id, tx.Hash(), payload, tx.Nonce(), sender, 31337); err != nil {
					t.Fatal(err)
				}
				rpc.receipts[tx.Hash()] = &types.Receipt{TxHash: tx.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
			}
			summary, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
			if err == nil || !(strings.Contains(err.Error(), "preflight revalidate") || strings.Contains(err.Error(), "revalidate signed attempt")) || summary.Resolved != 0 || summary.Unresolved != 1 {
				t.Fatalf("summary=%+v err=%v", summary, err)
			}
			count, err := s.UnresolvedSignedTransactionCount(ctx)
			if err != nil || count != 1 {
				t.Fatalf("unresolved=%d err=%v", count, err)
			}
			var sent int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id LIKE 'batch-5195-%' AND status='sending'`).Scan(&sent); err != nil || sent != 1 {
				t.Fatalf("sending=%d err=%v", sent, err)
			}
			rpc.failAt = 0
			rpc.reads = 0
			summary, err = s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
			if err != nil || summary.Resolved != 1 || rpc.sends != 0 {
				t.Fatalf("recovery=%+v sends=%d err=%v", summary, rpc.sends, err)
			}
		})
	}
}
