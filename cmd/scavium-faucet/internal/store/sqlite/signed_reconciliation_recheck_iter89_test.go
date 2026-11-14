package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// A receipt that was valid in the initial scan must not be committed if the
// chain reorganizes before the reconciliation write.
type reorgBetweenReads89 struct {
	reconciliationRPC86
	reads int
}

func (r *reorgBetweenReads89) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.reads++
	if r.reads == 2 {
		return nil, nil
	} // malformed/disappeared on recheck
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}
func TestReconciliationRechecksBeforeCommit89(t *testing.T) {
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
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('recheck-89',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "recheck-89", signed.Hash(), payload, signed.Nonce(), sender, 31337); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reorgBetweenReads89{reconciliationRPC86: reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful}}}
	summary, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err == nil || summary.Resolved != 0 || summary.Unresolved != 1 || rpc.reads != 2 {
		t.Fatalf("expected fail-closed recheck: summary=%+v err=%v reads=%d", summary, err, rpc.reads)
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("journal count %d: %v", count, err)
	}
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='recheck-89'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("claim status %s: %v", status, err)
	}
}
