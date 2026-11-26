package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2669-2670: legacy/native and dynamic-fee/token-style signed transfers
// cannot burn faucet funds by targeting the zero address, even for v0 rows.
func TestJournal2669ZeroRecipientRejectedWithoutDurableAttempt(t *testing.T) {
	for _, tc := range []struct {
		name    string
		dynamic bool
	}{{"native legacy", false}, {"token dynamic fee", true}} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('zero-2669','0x1234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			zero := common.Address{}
			var unsigned *types.Transaction
			if tc.dynamic {
				unsigned = types.NewTx(&types.DynamicFeeTx{ChainID: big.NewInt(31337), Nonce: 15, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(2), Gas: 100000, To: &zero, Value: big.NewInt(0), Data: []byte{0xa9, 0x05, 0x9c, 0xbb}})
			} else {
				unsigned = types.NewTx(&types.LegacyTx{Nonce: 15, GasPrice: big.NewInt(1), Gas: 21000, To: &zero, Value: big.NewInt(1)})
			}
			signed, err := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := signed.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, "zero-2669", signed.Hash(), raw, 15, crypto.PubkeyToAddress(key.PublicKey), 31337); err == nil {
				t.Fatal("zero recipient accepted")
			}
			count, err := s.UnresolvedSignedTransactionCount(ctx)
			if err != nil || count != 0 {
				t.Fatalf("persisted invalid attempt count=%d err=%v", count, err)
			}
		})
	}
}
