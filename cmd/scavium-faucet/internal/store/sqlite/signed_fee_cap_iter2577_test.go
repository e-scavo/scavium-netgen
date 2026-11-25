package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestPrepareSigned2577RejectsImpossibleDynamicFee(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	recipient := common.HexToAddress("0x1234")
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('fees-2577',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, recipient.Hex())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		tip, cap int64
		reject   bool
	}{
		{"tip-greater-than-cap", 3, 2, true},
		{"tip-equals-cap", 2, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			unsigned := types.NewTx(&types.DynamicFeeTx{ChainID: big.NewInt(31337), Nonce: 117, GasTipCap: big.NewInt(tc.tip), GasFeeCap: big.NewInt(tc.cap), Gas: 21000, To: &recipient, Value: big.NewInt(1)})
			signed, e := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
			if e != nil {
				t.Fatal(e)
			}
			raw, e := signed.MarshalBinary()
			if e != nil {
				t.Fatal(e)
			}
			e = s.PrepareSignedTransaction(ctx, "fees-2577", signed.Hash(), raw, 117, sender, 31337)
			if tc.reject {
				if e == nil || !strings.Contains(e.Error(), "priority fee exceeds") {
					t.Fatalf("expected rejection, got %v", e)
				}
				var n int
				if e = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&n); e != nil || n != 0 {
					t.Fatalf("journal count=%d err=%v", n, e)
				}
			} else if e != nil {
				t.Fatalf("valid signed transaction rejected: %v", e)
			}
		})
	}
}
