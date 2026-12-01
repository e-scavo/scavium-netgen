package sqlite

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// A provider can return a complete initial inspection and then fail when the
// whole-batch precommit barrier begins. The journal must remain recoverable.
type precommitRPC5192 struct {
	reconciliationRPC86
	reads  int
	failAt int
}

func (r *precommitRPC5192) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	r.reads++
	if r.reads == r.failAt {
		return nil, errors.New("precommit rpc unavailable")
	}
	return r.reconciliationRPC86.TransactionReceipt(ctx, hash)
}
func TestReconciliation5192PrecommitRPCFailureLeavesDurableAttempt(t *testing.T) {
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
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('barrier-5192',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "barrier-5192", signed.Hash(), payload, signed.Nonce(), sender, 31337); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &precommitRPC5192{reconciliationRPC86: reconciliationRPC86{chainID: 31337, height: 103, header: header, receipt: &types.Receipt{TxHash: signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}, failAt: 4}
	summary, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err == nil || !strings.Contains(err.Error(), "preflight revalidate") || summary.Resolved != 0 || summary.Unresolved != 1 || rpc.reads != 4 {
		t.Fatalf("barrier summary=%+v reads=%d err=%v", summary, rpc.reads, err)
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("journal count=%d err=%v", count, err)
	}
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='barrier-5192'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%s err=%v", status, err)
	}
	rpc.reads = 0
	rpc.failAt = 0
	summary, err = s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err != nil || summary.Resolved != 1 || rpc.sends != 0 {
		t.Fatalf("recovery summary=%+v err=%v sends=%d", summary, err, rpc.sends)
	}
}
