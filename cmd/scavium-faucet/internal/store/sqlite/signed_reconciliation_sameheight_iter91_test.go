package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// A replacement canonical block can have exactly the same height as the
// original receipt. Comparing heights alone must not authorize a payout.
type sameHeightReorg91 struct {
	reconciliationRPC86
	reads     int
	oldHeader *types.Header
	newHeader *types.Header
}

func (r *sameHeightReorg91) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.reads++
	receipt, err := r.reconciliationRPC86.TransactionReceipt(ctx, hash)
	if err != nil || receipt == nil {
		return receipt, err
	}
	copyReceipt := *receipt
	if r.reads >= 2 {
		copyReceipt.BlockHash = r.newHeader.Hash()
	} else {
		copyReceipt.BlockHash = r.oldHeader.Hash()
	}
	return &copyReceipt, nil
}
func (r *sameHeightReorg91) HeaderByNumber(ctx context.Context, number *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	if r.reads >= 2 {
		return r.newHeader, nil
	}
	return r.oldHeader, nil
}
func TestReconciliationRejectsSameHeightReorg91(t *testing.T) {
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
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('sameheight-91',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "sameheight-91", signed.Hash(), payload, signed.Nonce(), sender, 31337); err != nil {
		t.Fatal(err)
	}
	oldHeader := &types.Header{Number: big.NewInt(100), Extra: []byte("old")}
	newHeader := &types.Header{Number: big.NewInt(100), Extra: []byte("new")}
	rpc := &sameHeightReorg91{reconciliationRPC86: reconciliationRPC86{chainID: 31337, height: 104, receipt: &types.Receipt{TxHash: signed.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful}}, oldHeader: oldHeader, newHeader: newHeader}
	summary, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err == nil || summary.Resolved != 0 || summary.Unresolved != 1 || rpc.reads != 2 {
		t.Fatalf("same-height reorg accepted: %+v err=%v reads=%d", summary, err, rpc.reads)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='sameheight-91'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status %q: %v", status, err)
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("journal count %d: %v", count, err)
	}
	if rpc.sends != 0 {
		t.Fatal("reconciliation attempted broadcast")
	}
}
