package sqlite

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"testing"
)

func signedFixture93(t *testing.T, nonce uint64) (common.Hash, []byte, common.Address) {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	chainID := big.NewInt(31337)
	tx := types.NewTx(&types.LegacyTx{Nonce: nonce, GasPrice: big.NewInt(1), Gas: 21000, To: &common.Address{}, Value: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(chainID), key)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	return signed.Hash(), payload, crypto.PubkeyToAddress(key.PublicKey)
}
