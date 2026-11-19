package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestAuthority1029RejectsLegacyProxySlots(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	slots := map[string]common.Hash{
		"erc1822":  crypto.Keccak256Hash([]byte("PROXIABLE")),
		"rollback": common.BigToHash(new(big.Int).Sub(crypto.Keccak256Hash([]byte("eip1967.proxy.rollback")).Big(), big.NewInt(1))),
	}
	for name, slot := range slots {
		t.Run(name, func(t *testing.T) {
			m := authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}, owner: signer, storageSlots: map[common.Hash][]byte{slot: {1}}}
			if _, err := VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12); err == nil || !strings.Contains(err.Error(), "proxy") {
				t.Fatalf("expected legacy proxy rejection: %v", err)
			}
			delete(m.storageSlots, slot)
			if _, err := VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12); err != nil {
				t.Fatalf("ordinary contract rejected: %v", err)
			}
		})
	}
}

func TestAuthority1029LegacyProxyRejectsBeforeRoleFallback(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := crypto.Keccak256Hash([]byte("TOKEN_REGISTRAR_ROLE"))
	m := &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}, owner: signer, storageSlots: map[common.Hash][]byte{crypto.Keccak256Hash([]byte("PROXIABLE")): {1}}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}
	if _, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role); err == nil {
		t.Fatal("proxy incorrectly authorized by combined policy")
	}
	if _, err := VerifyERC20Role(context.Background(), m, 31337, contract, signer, 12, role); err == nil {
		t.Fatal("proxy incorrectly authorized by role")
	}
	if len(m.calls) != 0 {
		t.Fatal("role calls should not run for a detected proxy")
	}
}
