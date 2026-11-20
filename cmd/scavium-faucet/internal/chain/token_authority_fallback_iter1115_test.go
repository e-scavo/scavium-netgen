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

type changingOwner1115 struct {
	*roleAuthorityMock
	outputs [][]byte
	calls   int
	fail    error
}

func (m *changingOwner1115) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if len(msg.Data) == 4 && string(msg.Data) == string(crypto.Keccak256([]byte("owner()"))[:4]) {
		m.calls++
		if m.calls > 1 && m.fail != nil {
			return nil, m.fail
		}
		i := m.calls - 1
		if i >= len(m.outputs) {
			i = len(m.outputs) - 1
		}
		return m.outputs[i], nil
	}
	return m.roleAuthorityMock.CallContract(ctx, msg, at)
}
func ownerWord1115(a common.Address) []byte { b := make([]byte, 32); copy(b[12:], a.Bytes()); return b }
func TestAuthority1115RoleFallbackRechecksNegativeOwner(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	role := common.HexToHash("0x01")
	another := common.HexToAddress("0x4444444444444444444444444444444444444444")
	rpcFailure := errors.New("owner RPC unavailable on final read")
	for _, tc := range []struct {
		name  string
		final []byte
		fail  error
		ok    bool
	}{
		{"stable-nonowner", ownerWord1115(other), nil, true},
		{"became-owner", ownerWord1115(signer), nil, false},
		{"different-nonowner", ownerWord1115(another), nil, false},
		{"malformed-final-owner", []byte{1}, nil, false},
		{"failed-final-owner", nil, rpcFailure, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &changingOwner1115{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, outputs: [][]byte{ownerWord1115(other), tc.final}, fail: tc.fail}
			ev, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
			if tc.ok {
				if err != nil || ev.Mechanism != "access_control:"+role.Hex() {
					t.Fatalf("stable fallback rejected: ev=%+v err=%v", ev, err)
				}
			} else if err == nil || ev.Mechanism != "" {
				t.Fatalf("changed owner accepted: ev=%+v err=%v", ev, err)
			}
			if m.calls < 2 {
				t.Fatalf("owner() was not rechecked: %d", m.calls)
			}
			if tc.fail != nil && !errors.Is(err, tc.fail) {
				t.Fatalf("RPC cause lost: %v", err)
			}
		})
	}
}
