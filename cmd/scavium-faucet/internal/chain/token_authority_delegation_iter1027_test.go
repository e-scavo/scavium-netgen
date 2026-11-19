package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestAuthority1027RejectsDelegatedAndPush0ProxyBytecode(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := crypto.Keccak256Hash([]byte("TOKEN_REGISTRAR_ROLE"))
	delegated := append([]byte{0xef, 0x01, 0x00}, signer.Bytes()...)
	push0 := append([]byte{0x36, 0x5f, 0x5f, 0x37, 0x5f, 0x5f, 0x36, 0x5f, 0x73}, signer.Bytes()...)
	push0 = append(push0, common.FromHex("0x5af43d5f5f3e3d5ffd5bf3")...)
	for _, tc := range []struct {
		name string
		code []byte
	}{
		{"eip7702", delegated},
		{"push0_minimal_proxy", push0},
		{"embedded_push0_proxy", append(append([]byte{0x60, 0x00}, push0...), 0x00)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := authorityMock{chain: 31337, latest: 100, code: tc.code, owner: signer}
			calls := []struct {
				name   string
				verify func() (AuthorityEvidence, error)
			}{
				{"owner", func() (AuthorityEvidence, error) {
					return VerifyERC20Owner(context.Background(), base, 31337, contract, signer, 12)
				}},
				{"role", func() (AuthorityEvidence, error) {
					return VerifyERC20Role(context.Background(), &roleAuthorityMock{authorityMock: base, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, 31337, contract, signer, 12, role)
				}},
				{"combined", func() (AuthorityEvidence, error) {
					return VerifyERC20Authority(context.Background(), base, 31337, contract, signer, 12, role)
				}},
			}
			for _, call := range calls {
				t.Run(call.name, func(t *testing.T) {
					ev, err := call.verify()
					if err == nil || ev.Mechanism != "" || !strings.Contains(err.Error(), "manual review") {
						t.Fatalf("unexpected authority: %+v err=%v", ev, err)
					}
				})
			}
		})
	}
}
