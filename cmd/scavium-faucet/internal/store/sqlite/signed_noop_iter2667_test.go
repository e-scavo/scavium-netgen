package sqlite

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestJournal2667RejectsLegacySignedNoopBeforePersistence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('noop-2667','0x1234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	to := common.HexToAddress("0x0000000000000000000000000000000000001234")
	tx := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 21000, To: &to, Value: big.NewInt(0)})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "noop-2667", signed.Hash(), raw, 7, crypto.PubkeyToAddress(key.PublicKey), 31337); err == nil {
		t.Fatal("legacy no-op payout was journaled")
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 0 {
		t.Fatalf("invalid signed attempt persisted: count=%d err=%v", count, err)
	}
}

// Iter2668: token transfers legitimately carry zero native value. The no-op
// guard must distinguish them from empty transactions, including EIP-1559.
func TestJournal2668DynamicFeeNoopRejectedButCalldataPreserved(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   []byte
		accept bool
	}{
		{name: "empty no-op", data: nil, accept: false},
		{name: "token calldata", data: []byte{0xa9, 0x05, 0x9c, 0xbb}, accept: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('dynamic-2668','0x1234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			to := common.HexToAddress("0x0000000000000000000000000000000000001234")
			tx := types.NewTx(&types.DynamicFeeTx{ChainID: big.NewInt(31337), Nonce: 8, GasTipCap: big.NewInt(1), GasFeeCap: big.NewInt(2), Gas: 100000, To: &to, Value: big.NewInt(0), Data: tc.data})
			signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(31337)), key)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := signed.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			err = s.PrepareSignedTransaction(ctx, "dynamic-2668", signed.Hash(), raw, 8, crypto.PubkeyToAddress(key.PublicKey), 31337)
			if (err == nil) != tc.accept {
				t.Fatalf("accept=%v err=%v", tc.accept, err)
			}
			count, err := s.UnresolvedSignedTransactionCount(ctx)
			if err != nil {
				t.Fatal(err)
			}
			expected := 0
			if tc.accept {
				expected = 1
			}
			if count != expected {
				t.Fatalf("count=%d expected=%d", count, expected)
			}
		})
	}
}
