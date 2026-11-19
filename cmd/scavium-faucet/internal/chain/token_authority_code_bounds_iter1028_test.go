package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// All entrypoints must fail closed before making positive authority calls on
// oversized or malformed delegated runtime code.
func TestAuthority1028RejectsOversizedAndMalformedDelegation(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := crypto.Keccak256Hash([]byte("TOKEN_REGISTRAR_ROLE"))
	for _, tc := range []struct {
		name string
		code []byte
	}{
		{"oversized", make([]byte, 24577)},
		{"truncated_delegation", []byte{0xef, 0x01}},
		{"malformed_delegation", []byte{0xef, 0x01, 0x02, 0x03}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := authorityMock{chain: 31337, latest: 100, code: tc.code, owner: signer}
			checks := []struct {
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
			for _, check := range checks {
				t.Run(check.name, func(t *testing.T) {
					evidence, err := check.verify()
					if err == nil || !strings.Contains(err.Error(), "manual review") || evidence.Mechanism != "" {
						t.Fatalf("unexpected approval: %+v err=%v", evidence, err)
					}
				})
			}
		})
	}
}
