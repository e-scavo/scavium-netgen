package sqlite

import (
	"context"
	"crypto/ecdsa"
	"testing"

	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestResolveConfirmedSignedAttemptAtomicAndFailClosed(t *testing.T) {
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
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('reconcile-83',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "reconcile-83", signed.Hash(), payload, signed.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	invalid := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: false, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
	if err := s.ResolveConfirmedSignedAttempt(ctx, "reconcile-83", invalid); err == nil {
		t.Fatal("unconfirmed evidence accepted")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id = 'reconcile-83'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status %s: %v", status, err)
	}
	valid := chain.SignedAttemptInspection{Hash: signed.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
	wrong := valid
	wrong.Hash = common.HexToHash("0xbeef")
	if err := s.ResolveConfirmedSignedAttempt(ctx, "reconcile-83", wrong); err == nil {
		t.Fatal("wrong hash accepted")
	}
	if err := s.ResolveConfirmedSignedAttempt(ctx, "reconcile-83", valid); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id = 'reconcile-83'`).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("status %s: %v", status, err)
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 0 {
		t.Fatalf("pending %d: %v", count, err)
	}
	if err := s.ResolveConfirmedSignedAttempt(ctx, "reconcile-83", valid); err == nil {
		t.Fatal("duplicate resolution accepted")
	}
	var rows int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='reconcile-83' AND tx_hash=?`, signed.Hash().Hex()).Scan(&rows); err != nil || rows != 1 {
		t.Fatalf("transactions %d: %v", rows, err)
	}
}

func signedReconciliationTestTx(t *testing.T, key *ecdsa.PrivateKey) *types.Transaction {
	t.Helper()
	raw := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 21000, To: func() *common.Address { a := common.HexToAddress("0x1234"); return &a }(), Value: big.NewInt(1)})
	signed, err := types.SignTx(raw, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}
