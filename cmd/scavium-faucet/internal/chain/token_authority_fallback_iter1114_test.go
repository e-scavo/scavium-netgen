package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// An owner ABI failure and a valid non-owner are different decisions even
// when the same trusted RPC advertises a positive AccessControl role.
func TestAuthority1114OwnerDecisionMatrix(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	validOther := make([]byte, 32)
	copy(validOther[12:], other.Bytes())
	validSigner := make([]byte, 32)
	copy(validSigner[12:], signer.Bytes())
	cases := []struct {
		name      string
		output    []byte
		mechanism string
		wantErr   error
		roleCall  bool
	}{
		{name: "owner-match", output: validSigner, mechanism: "owner()"},
		{name: "owner-mismatch", output: validOther, mechanism: "access_control:" + role.Hex(), roleCall: true},
		{name: "malformed-owner", output: []byte{0x01}, wantErr: errAuthorityOwnerMalformed},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := &malformedOwner1111{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, output: tc.output}
			ev, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) || ev.Mechanism != "" {
					t.Fatalf("expected failure %v, got ev=%+v err=%v", tc.wantErr, ev, err)
				}
			} else if err != nil || ev.Mechanism != tc.mechanism {
				t.Fatalf("expected mechanism %q, got ev=%+v err=%v", tc.mechanism, ev, err)
			}
			if (m.roleCalls > 0) != tc.roleCall {
				t.Fatalf("unexpected hasRole RPC calls: %d", m.roleCalls)
			}
		})
	}
}
