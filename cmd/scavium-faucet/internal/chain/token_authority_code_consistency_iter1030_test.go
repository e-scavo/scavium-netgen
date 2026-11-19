package chain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

type authorityCodeDrift1030 struct {
	authorityMock
	reads   int
	second  []byte
	failure error
}

func (m *authorityCodeDrift1030) CodeAt(ctx context.Context, addr common.Address, at *big.Int) ([]byte, error) {
	m.reads++
	if m.reads > 1 {
		if m.failure != nil {
			return nil, m.failure
		}
		return m.second, nil
	}
	return m.authorityMock.CodeAt(ctx, addr, at)
}
func TestAuthority1030RejectsInconsistentPinnedCode(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, tc := range []struct {
		name      string
		second    []byte
		failure   error
		wantError bool
	}{
		{"changed", []byte{0x61}, nil, true},
		{"removed", nil, nil, true},
		{"RPC error", nil, errors.New("offline"), true},
		{"stable", []byte{0x60}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := &authorityCodeDrift1030{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, second: tc.second, failure: tc.failure}
			ev, err := VerifyERC20Owner(context.Background(), mock, 31337, contract, signer, 12)
			if (err != nil) != tc.wantError {
				t.Fatalf("evidence=%+v err=%v", ev, err)
			}
			if mock.reads != 2 {
				t.Fatalf("code reads=%d, want 2", mock.reads)
			}
			if tc.wantError && ev.Mechanism != "" {
				t.Fatalf("positive evidence after code drift: %+v", ev)
			}
			if tc.name == "changed" && !strings.Contains(err.Error(), "code changed") {
				t.Fatal(err)
			}
		})
	}
}
func TestAuthority1030CombinedOwnerRejectsCodeDrift(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	mock := &authorityCodeDrift1030{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, second: []byte{0x61}}
	ev, err := VerifyERC20Authority(context.Background(), mock, 31337, contract, signer, 12, common.Hash{})
	if err == nil || ev.Mechanism != "" {
		t.Fatalf("evidence=%+v err=%v", ev, err)
	}
}

type authorityRoleCodeDrift1030 struct {
	*roleAuthorityMock
	reads int
}

func (m *authorityRoleCodeDrift1030) CodeAt(ctx context.Context, addr common.Address, at *big.Int) ([]byte, error) {
	m.reads++
	if m.reads > 1 {
		return []byte{0x61}, nil
	}
	return m.roleAuthorityMock.CodeAt(ctx, addr, at)
}
func TestAuthority1030RoleRejectsCodeDrift(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	mock := &authorityRoleCodeDrift1030{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}}
	ev, err := VerifyERC20Role(context.Background(), mock, 31337, contract, signer, 12, role)
	if err == nil || ev.Mechanism != "" || mock.reads != 2 {
		t.Fatalf("evidence=%+v err=%v reads=%d", ev, err, mock.reads)
	}
}
