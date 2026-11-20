package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"testing"
)

// A second independent SQLite connection must recover the durable signed
// transaction without broadcasting it again, and the first must see the result.
func TestJournal1180CrossHandleConfirmedRecovery(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	signed := signedReconciliationTestTx(t, key)
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	_, err = first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('journal1180',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err := first.PrepareSignedTransaction(ctx, "journal1180", signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 100, receiptErr: ethereum.NotFound}
	pending, err := second.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err != nil || pending.Unresolved != 1 || pending.Resolved != 0 {
		t.Fatalf("pending %+v: %v", pending, err)
	}
	rpc.receiptErr = nil
	rpc.header = header
	rpc.receipt = &types.Receipt{TxHash: signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
	rpc.height = 101
	result, err := second.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err != nil || result.Resolved != 1 || result.Unresolved != 0 {
		t.Fatalf("resolved %+v: %v", result, err)
	}
	var status string
	if err := first.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='journal1180'`).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("first handle status=%q err=%v", status, err)
	}
	count, err := first.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 0 {
		t.Fatalf("remaining=%d err=%v", count, err)
	}
	again, err := first.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err != nil || again.Inspected != 0 {
		t.Fatalf("repeated reconciliation %+v: %v", again, err)
	}
	if rpc.sends != 0 {
		t.Fatalf("unexpected broadcasts: %d", rpc.sends)
	}
}

// Confirmation depth must not be bypassed by switching SQLite connections.
func TestJournal1181CrossHandleConfirmationDepth(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	signed := signedReconciliationTestTx(t, key)
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	_, err = first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('journal1181',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err := first.PrepareSignedTransaction(ctx, "journal1181", signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 100, header: header, receipt: &types.Receipt{TxHash: signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	for _, s := range []*Store{first, second} {
		result, err := s.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
		if err != nil || result.Resolved != 0 || result.Unresolved != 1 {
			t.Fatalf("premature resolution %+v: %v", result, err)
		}
	}
	rpc.height = 101
	result, err := second.ReconcileConfirmedSignedTransactions(ctx, rpc, 2)
	if err != nil || result.Resolved != 1 {
		t.Fatalf("mature resolution %+v: %v", result, err)
	}
	if rpc.sends != 0 {
		t.Fatalf("unexpected broadcasts: %d", rpc.sends)
	}
}
