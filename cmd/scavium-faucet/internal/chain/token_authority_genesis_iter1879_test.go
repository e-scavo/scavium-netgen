package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1879: the chain verifier and durable activation must agree on the
// minimum canonical evidence height. Genesis-only confirmation is not a
// valid grant even when an RPC supplies plausible contract metadata.
func TestAuthority1879RejectsGenesisHeightEvidence(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, tc := range []struct {
		name          string
		latest        uint64
		confirmations uint64
		wantOK        bool
	}{
		{"genesis-only", 12, 12, false},
		{"genesis-after-one", 1, 1, false},
		{"first-post-genesis", 13, 12, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpc := authorityMock{chain: 31337, latest: tc.latest, code: []byte{0x60}, owner: signer}
			ev, err := VerifyERC20Owner(context.Background(), rpc, 31337, contract, signer, tc.confirmations)
			if tc.wantOK {
				if err != nil || ev.Block != 1 {
					t.Fatalf("valid post-genesis authority rejected: evidence=%+v err=%v", ev, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), "non-genesis") || ev.Block != 0 {
				t.Fatalf("genesis authority accepted: evidence=%+v err=%v", ev, err)
			}
		})
	}
}

// Iter1880: all three public authority entrypoints share the same durable
// canonical-height precondition; neither role fallback nor a direct role grant
// may bypass it.
func TestAuthority1880GenesisRejectsRoleAndCombined(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x1234")
	for _, tc := range []struct {
		name   string
		verify func(*roleAuthorityMock) (AuthorityEvidence, error)
	}{
		{"direct-role", func(m *roleAuthorityMock) (AuthorityEvidence, error) {
			return VerifyERC20Role(context.Background(), m, 31337, contract, signer, 12, role)
		}},
		{"combined", func(m *roleAuthorityMock) (AuthorityEvidence, error) {
			return VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 12, code: []byte{0x60}, owner: signer}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}
			ev, err := tc.verify(m)
			if err == nil || !strings.Contains(err.Error(), "non-genesis") || ev.Mechanism != "" || len(m.calls) != 0 {
				t.Fatalf("genesis authority accepted or contract queried: evidence=%+v err=%v calls=%d", ev, err, len(m.calls))
			}
		})
	}
}
