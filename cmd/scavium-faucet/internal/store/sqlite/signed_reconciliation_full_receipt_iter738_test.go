package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter737-738: each independent double-read is internally stable, yet the
// provider can switch receipt metadata between the initial and commit pass.
type metadataDrift738 struct {
	reconciliationRPC86
	reads    int
	mutation string
}

func (r *metadataDrift738) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.reads++
	receipt, err := r.reconciliationRPC86.TransactionReceipt(ctx, hash)
	if err != nil || receipt == nil {
		return receipt, err
	}
	copyReceipt := *receipt
	if r.reads >= 3 {
		switch r.mutation {
		case "cumulative-gas":
			copyReceipt.CumulativeGasUsed++
		case "transaction-index":
			copyReceipt.TransactionIndex++
		case "effective-gas-price":
			copyReceipt.EffectiveGasPrice = big.NewInt(2)
		case "log-data":
			copyReceipt.Logs = []*types.Log{{Address: common.HexToAddress("0x0000000000000000000000000000000000000001"), Data: []byte{1}}}
		}
	}
	return &copyReceipt, nil
}

func TestReconciliation738RejectsCrossPassReceiptMetadataDrift(t *testing.T) {
	for _, mutation := range []string{"stable", "cumulative-gas", "transaction-index", "effective-gas-price", "log-data"} {
		t.Run(mutation, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			sender := crypto.PubkeyToAddress(key.PublicKey)
			signed := signedReconciliationTestTx(t, key)
			payload, err := signed.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('receipt-738',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "receipt-738", signed.Hash(), payload, signed.Nonce(), sender, 31337); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			rpc := &metadataDrift738{reconciliationRPC86: reconciliationRPC86{chainID: 31337, height: 103, header: header, receipt: &types.Receipt{TxHash: signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, mutation: mutation}
			summary, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
			var status string
			if scanErr := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='receipt-738'`).Scan(&status); scanErr != nil {
				t.Fatal(scanErr)
			}
			count, countErr := s.UnresolvedSignedTransactionCount(ctx)
			if countErr != nil {
				t.Fatal(countErr)
			}
			if mutation == "stable" {
				if err != nil || summary.Resolved != 1 || status != "confirmed" || count != 0 {
					t.Fatalf("stable rejected: %+v err=%v status=%s count=%d", summary, err, status, count)
				}
			} else if err == nil || summary.Resolved != 0 || status != "sending" || count != 1 {
				t.Fatalf("drift committed: %+v err=%v status=%s count=%d", summary, err, status, count)
			}
			if rpc.sends != 0 {
				t.Fatal("reconciliation rebroadcasted transaction")
			}
		})
	}
}
