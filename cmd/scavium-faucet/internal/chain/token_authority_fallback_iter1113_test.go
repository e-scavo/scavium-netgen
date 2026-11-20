package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// The role fallback is gated on a typed, canonical negative owner decision.
func TestAuthority1113FallbackRequiresTypedOwnerMismatch(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	role := common.HexToHash("0x01")
	output := make([]byte, 32)
	copy(output[12:], other.Bytes())
	mock := &malformedOwner1111{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, output: output}
	_, err := verifyOwnerAt(context.Background(), mock, contract, signer, nil)
	if !errors.Is(err, errAuthorityOwnerMismatch) {
		t.Fatalf("expected typed mismatch: %v", err)
	}
	ev, err := VerifyERC20Authority(context.Background(), mock, 31337, contract, signer, 12, role)
	if err != nil || ev.Mechanism != "access_control:"+role.Hex() {
		t.Fatalf("valid role fallback failed: %v, %+v", err, ev)
	}
}
