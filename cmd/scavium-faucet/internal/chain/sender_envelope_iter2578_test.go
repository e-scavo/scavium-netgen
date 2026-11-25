package chain

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"testing"
)

func TestSameSignedEnvelope2578RejectsPriorityFeeAndAccessListChanges(t *testing.T) {
	to := common.HexToAddress("0x1234")
	makeDynamic := func(tip int64, list types.AccessList) *types.Transaction {
		return types.NewTx(&types.DynamicFeeTx{ChainID: big.NewInt(31337), Nonce: 7, GasTipCap: big.NewInt(tip), GasFeeCap: big.NewInt(9), Gas: 100000, To: &to, Value: big.NewInt(1), AccessList: list})
	}
	base := makeDynamic(2, nil)
	if !sameSignedEnvelope2578(base, makeDynamic(2, nil)) {
		t.Fatal("equal dynamic envelopes rejected")
	}
	if sameSignedEnvelope2578(base, makeDynamic(3, nil)) {
		t.Fatal("changed EIP-1559 tip accepted")
	}
	access := types.AccessList{{Address: common.HexToAddress("0x5678")}}
	if sameSignedEnvelope2578(base, makeDynamic(2, access)) {
		t.Fatal("changed dynamic access list accepted")
	}
	makeAccess := func(list types.AccessList) *types.Transaction {
		return types.NewTx(&types.AccessListTx{ChainID: big.NewInt(31337), Nonce: 7, GasPrice: big.NewInt(9), Gas: 100000, To: &to, Value: big.NewInt(1), AccessList: list})
	}
	if sameSignedEnvelope2578(makeAccess(nil), makeAccess(access)) {
		t.Fatal("changed EIP-2930 access list accepted")
	}
	if !sameSignedEnvelope2578(makeAccess(access), makeAccess(access)) {
		t.Fatal("equal access list rejected")
	}
}
