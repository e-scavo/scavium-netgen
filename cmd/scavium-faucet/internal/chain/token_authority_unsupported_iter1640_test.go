package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// Iter1640: a deployer address or a contract-wallet signer is not proof of
// current ERC20 ownership. EIP-1271 signatures and deployer history are not
// accepted authority mechanisms; manual review remains the safe fallback.
func TestAuthority1640RejectsDeployerAndContractWalletWithoutOwnerGrant(t *testing.T) {
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	actualOwner := common.HexToAddress("0x3333333333333333333333333333333333333333")
	for _, label := range []string{"deployer_without_current_owner_rights", "eip1271_wallet_without_owner_rights"} {
		t.Run(label, func(t *testing.T) {
			rpc := authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}, owner: actualOwner}
			evidence, err := VerifyERC20Authority(context.Background(), rpc, 31337, contract, signer, 12, common.Hash{})
			if err == nil || evidence.Mechanism != "" {
				t.Fatalf("unsupported authority must fail closed: evidence=%+v err=%v", evidence, err)
			}
		})
	}
}
