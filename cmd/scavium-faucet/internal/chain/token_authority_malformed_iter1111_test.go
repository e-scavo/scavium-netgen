package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type malformedOwner1111 struct {
	*roleAuthorityMock
	output    []byte
	roleCalls int
}

func (m *malformedOwner1111) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if len(msg.Data) == 4 && string(msg.Data) == string(crypto.Keccak256([]byte("owner()"))[:4]) {
		return m.output, nil
	}
	if len(msg.Data) >= 4 && string(msg.Data[:4]) == string(crypto.Keccak256([]byte("hasRole(bytes32,address)"))[:4]) {
		m.roleCalls++
	}
	return m.roleAuthorityMock.CallContract(ctx, msg, at)
}
func TestAuthority1111MalformedOwnerCannotFallbackToRole(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	for _, tc := range []struct {
		name   string
		output []byte
	}{
		{"empty", nil},
		{"short", make([]byte, 31)},
		{"long", make([]byte, 33)},
		{"noncanonical-padding", append([]byte{1}, make([]byte, 31)...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &malformedOwner1111{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, output: tc.output}
			ev, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
			if !errors.Is(err, errAuthorityOwnerMalformed) || ev.Mechanism != "" || m.roleCalls != 0 {
				t.Fatalf("malformed owner fallback: ev=%+v err=%v roleCalls=%d", ev, err, m.roleCalls)
			}
		})
	}
}
