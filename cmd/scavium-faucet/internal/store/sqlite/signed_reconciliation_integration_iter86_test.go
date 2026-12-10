package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type reconciliationRPC86 struct {
	receipt    *types.Receipt
	receiptErr error
	height     uint64
	chainID    int64
	header     *types.Header
	sends      int
}

func (c *reconciliationRPC86) ChainID(context.Context) (*big.Int, error) {
	return big.NewInt(c.chainID), nil
}
func (c *reconciliationRPC86) BalanceAt(context.Context, common.Address, *big.Int) (*big.Int, error) {
	return big.NewInt(0), nil
}
func (c *reconciliationRPC86) NonceAt(context.Context, common.Address, *big.Int) (uint64, error) {
	return 0, nil
}
func (c *reconciliationRPC86) SuggestGasPrice(context.Context) (*big.Int, error) {
	return big.NewInt(1), nil
}
func (c *reconciliationRPC86) SendTransaction(context.Context, *types.Transaction) error {
	c.sends++
	return errors.New("unexpected broadcast")
}
func (c *reconciliationRPC86) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	return c.receipt, c.receiptErr
}
func (c *reconciliationRPC86) BlockNumber(context.Context) (uint64, error) { return c.height, nil }
func (c *reconciliationRPC86) HeaderByNumber(_ context.Context, number *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(c, &header6565, &err6565)
	if c.header == nil {
		return nil, errors.New("missing canonical header")
	}
	return c.header, nil
}

func TestReconcileDurableJournalRecovery86(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	bytes, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('recovery-86',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "recovery-86", signed.Hash(), bytes, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 100, receiptErr: ethereum.NotFound}
	check := func(wantResolved, wantPending int) {
		t.Helper()
		summary, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
		if err != nil {
			t.Fatal(err)
		}
		if summary.Resolved != wantResolved || summary.Unresolved != wantPending || summary.Inspected != 1 {
			t.Fatalf("summary: %+v", summary)
		}
	}
	check(0, 1)
	rpc.receiptErr = nil
	rpc.header = &types.Header{Number: big.NewInt(100)}
	rpc.receipt = &types.Receipt{TxHash: signed.Hash(), BlockHash: rpc.header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	check(0, 1)
	rpc.height = 101
	check(1, 0)
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 0 {
		t.Fatalf("pending %d: %v", count, err)
	}
	summary, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err != nil || summary.Inspected != 0 {
		t.Fatalf("second pass %+v %v", summary, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='recovery-86'`).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status %s %v", status, err)
	}
	if rpc.sends != 0 {
		t.Fatalf("reconciliation broadcast %d times", rpc.sends)
	}
}

func TestReconcileRevertedNeverRequeues86(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('reverted-86',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "reverted-86", signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 105, header: header, receipt: &types.Receipt{TxHash: signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusFailed}}
	summary, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err != nil || summary.Resolved != 0 || summary.Unresolved != 1 {
		t.Fatalf("summary %+v %v", summary, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='reverted-86'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status %s %v", status, err)
	}
	if rpc.sends != 0 {
		t.Fatal("unexpected retransmission")
	}
}
