package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter5151: each successful inspection now performs three receipt reads,
// including a final evidence fence. Cross-pass drift is rejected during the
// first inspection when it begins at the third read; no pre-commit mutation occurs.
type receiptDrift723 struct {
	reconciliationRPC86
	reads int
	drift bool
}

func (r *receiptDrift723) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.reads++
	receipt, err := r.reconciliationRPC86.TransactionReceipt(ctx, hash)
	if err != nil || receipt == nil {
		return receipt, err
	}
	copyReceipt := *receipt
	if r.drift && r.reads >= 3 {
		copyReceipt.GasUsed++
	}
	return &copyReceipt, nil
}
func TestReconciliation723RejectsReceiptGasDriftBetweenInspections(t *testing.T) {
	for _, drift := range []bool{false, true} {
		t.Run(map[bool]string{false: "stable", true: "gas-drift"}[drift], func(t *testing.T) {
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
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('receipt-723',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex())
			if err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "receipt-723", signed.Hash(), payload, signed.Nonce(), sender, 31337); err != nil {
				t.Fatal(err)
			}
			header := &types.Header{Number: big.NewInt(100)}
			rpc := &receiptDrift723{reconciliationRPC86: reconciliationRPC86{chainID: 31337, height: 103, header: header, receipt: &types.Receipt{TxHash: signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, drift: drift}
			summary, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
			// Iter5192: initial inspection, whole-batch precommit barrier, and
			// immediate pre-commit fence each perform three receipt reads.
			expectedReads := 9
			if drift {
				expectedReads = 3
			}
			if rpc.reads != expectedReads {
				t.Fatalf("expected fenced receipt observations %d; got %d, err=%v", expectedReads, rpc.reads, err)
			}
			var status string
			if err2 := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='receipt-723'`).Scan(&status); err2 != nil {
				t.Fatal(err2)
			}
			count, err2 := s.UnresolvedSignedTransactionCount(ctx)
			if err2 != nil {
				t.Fatal(err2)
			}
			if drift {
				if err == nil || summary.Resolved != 0 || summary.Unresolved != 1 || status != "sending" || count != 1 {
					t.Fatalf("drift committed: %+v err=%v status=%s count=%d", summary, err, status, count)
				}
			} else {
				if err != nil || summary.Resolved != 1 || status != "confirmed" || count != 0 {
					t.Fatalf("stable receipt rejected: %+v err=%v status=%s count=%d", summary, err, status, count)
				}
			}
			if rpc.sends != 0 {
				t.Fatal("recovery rebroadcasted signed transaction")
			}
		})
	}
}
func TestReconciliation723RejectsNilContext(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.ReconcileConfirmedSignedTransactions(nil, nil, 2); err == nil {
		t.Fatal("nil context accepted")
	}
}
