package sqlite

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

func signedFixture93(t *testing.T, nonce uint64) (common.Hash, []byte, common.Address) {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	chainID := big.NewInt(31337)
	tx := types.NewTx(&types.LegacyTx{Nonce: nonce, GasPrice: big.NewInt(1), Gas: 21000, To: func() *common.Address {
		a := common.HexToAddress("0x0000000000000000000000000000000000001234")
		return &a
	}(), Value: big.NewInt(1)})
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
