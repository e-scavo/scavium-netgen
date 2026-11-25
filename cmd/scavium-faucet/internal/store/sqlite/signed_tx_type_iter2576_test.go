package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/holiman/uint256"
)

func TestPrepareSigned2576RejectsCodeAndBlobTransactions(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	recipient := common.HexToAddress("0x1234")
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('types-2576',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, recipient.Hex())
	if err != nil {
		t.Fatal(err)
	}
	u := uint256.NewInt
	cases := []struct {
		name string
		tx   *types.Transaction
	}{
		{"setcode", types.NewTx(&types.SetCodeTx{ChainID: u(31337), Nonce: 101, GasTipCap: u(1), GasFeeCap: u(2), Gas: 50000, To: recipient, Value: u(1)})},
		{"blob", types.NewTx(&types.BlobTx{ChainID: u(31337), Nonce: 101, GasTipCap: u(1), GasFeeCap: u(2), Gas: 50000, To: recipient, Value: u(1), BlobFeeCap: u(1)})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			signed, e := types.SignTx(tc.tx, types.LatestSignerForChainID(big.NewInt(31337)), key)
			if e != nil {
				t.Fatal(e)
			}
			raw, e := signed.MarshalBinary()
			if e != nil {
				t.Fatal(e)
			}
			e = s.PrepareSignedTransaction(ctx, "types-2576", signed.Hash(), raw, 101, sender, 31337)
			if e == nil || !strings.Contains(e.Error(), "unsupported signed faucet payout") {
				t.Fatalf("expected type rejection: %v", e)
			}
			var n int
			if e = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&n); e != nil || n != 0 {
				t.Fatalf("journal n=%d err=%v", n, e)
			}
		})
	}
	unsigned := types.NewTx(&types.DynamicFeeTx{ChainID: big.NewInt(31337), Nonce: 101, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(2), Gas: 21000, To: &recipient, Value: big.NewInt(1)})
	signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "types-2576", signed.Hash(), raw, 101, sender, 31337); err != nil {
		t.Fatalf("ordinary dynamic-fee payout rejected: %v", err)
	}
}
