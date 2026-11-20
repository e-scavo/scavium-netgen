package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

type authorityNetworkDrift1011 struct {
	authorityMock
	chainCalls int
	headCalls  int
	finalChain int64
	finalHead  uint64
}

func (m *authorityNetworkDrift1011) ChainID(ctx context.Context) (*big.Int, error) {
	m.chainCalls++
	if m.chainCalls > 1 {
		return big.NewInt(m.finalChain), nil
	}
	return big.NewInt(m.chain), nil
}
func (m *authorityNetworkDrift1011) BlockNumber(ctx context.Context) (uint64, error) {
	m.headCalls++
	if m.headCalls > 1 {
		return m.finalHead, nil
	}
	return m.latest, nil
}
func TestAuthority1011RejectsNetworkDriftAfterPositiveOwner(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, tc := range []struct {
		name   string
		chain  int64
		head   uint64
		reject bool
	}{
		{"chain drift", 1, 100, true},
		{"head regression", 31337, 99, true},
		{"stable", 31337, 100, false},
		{"advanced head", 31337, 101, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &authorityNetworkDrift1011{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, finalChain: tc.chain, finalHead: tc.head}
			ev, err := VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12)
			if (err != nil) != tc.reject {
				t.Fatalf("evidence=%+v error=%v", ev, err)
			}
			if tc.reject && ev.Mechanism != "" {
				t.Fatalf("unexpected authority evidence: %+v", ev)
			}
			expectedChain := 2
			if !tc.reject {
				expectedChain = 3
			}
			if m.chainCalls != expectedChain || (tc.chain == 31337 && m.headCalls != expectedChain) {
				t.Fatalf("rechecks chain=%d head=%d", m.chainCalls, m.headCalls)
			}
		})
	}
}
func TestAuthority1011NetworkDriftRejectsCombinedOwner(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	m := &authorityNetworkDrift1011{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, finalChain: 1, finalHead: 100}
	_, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, common.Hash{})
	if err == nil || !strings.Contains(err.Error(), "chain changed") {
		t.Fatalf("expected fail-closed drift: %v", err)
	}
}

type authorityRoleDrift1011 struct {
	*roleAuthorityMock
	chainReads int
	headReads  int
	finalChain int64
	finalHead  uint64
}

func (m *authorityRoleDrift1011) ChainID(context.Context) (*big.Int, error) {
	m.chainReads++
	if m.chainReads > 1 {
		return big.NewInt(m.finalChain), nil
	}
	return big.NewInt(m.chain), nil
}
func (m *authorityRoleDrift1011) BlockNumber(context.Context) (uint64, error) {
	m.headReads++
	if m.headReads > 1 {
		return m.finalHead, nil
	}
	return m.latest, nil
}
func TestAuthority1011RoleRejectsFinalChainAndDepthDrift(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	for _, tc := range []struct {
		name   string
		chain  int64
		head   uint64
		reject bool
	}{
		{"changed chain", 1, 100, true}, {"reduced depth", 31337, 99, true}, {"stable", 31337, 100, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &authorityRoleDrift1011{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, finalChain: tc.chain, finalHead: tc.head}
			ev, err := VerifyERC20Role(context.Background(), m, 31337, contract, signer, 12, role)
			if (err != nil) != tc.reject {
				t.Fatalf("evidence=%+v error=%v", ev, err)
			}
			if tc.reject && ev.Mechanism != "" {
				t.Fatalf("unexpected authority: %+v", ev)
			}
		})
	}
}
