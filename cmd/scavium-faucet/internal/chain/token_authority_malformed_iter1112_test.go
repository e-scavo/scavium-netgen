package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// A malformed owner response must remain distinguishable from a valid
// non-owner result even when no operator role was configured.
func TestAuthority1112MalformedOwnerWithoutRoleFailsClosed(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	m := &malformedOwner1111{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, output: []byte{0x01}}
	_, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, common.Hash{})
	if !errors.Is(err, errAuthorityOwnerMalformed) || m.roleCalls != 0 {
		t.Fatalf("expected malformed owner error without role, got %v; role calls %d", err, m.roleCalls)
	}
}

// Valid ABI encoding with a different owner is an ordinary negative owner
// decision; it must still permit an explicitly configured role fallback.
func TestAuthority1112CanonicalNonOwnerStillAllowsConfiguredRole(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	role := common.HexToHash("0x01")
	output := make([]byte, 32)
	copy(output[12:], other.Bytes())
	m := &malformedOwner1111{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, output: output}
	ev, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
	if err != nil || ev.Mechanism != "access_control:"+role.Hex() || m.roleCalls == 0 {
		t.Fatalf("expected legitimate role fallback, ev=%+v err=%v role calls=%d", ev, err, m.roleCalls)
	}
}
