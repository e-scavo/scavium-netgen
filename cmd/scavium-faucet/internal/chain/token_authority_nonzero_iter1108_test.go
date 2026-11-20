package chain

import (
	"bytes"
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Nonzero uint256 values must be compared byte-for-byte, not treated as
// interchangeable merely because both decode successfully.
type nonzeroDrift1108 struct {
	roleAuthorityMock
	reads [2]int
	drift string
}

func (m *nonzeroDrift1108) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	index := -1
	if bytes.Equal(msg.Data, crypto.Keccak256([]byte("totalSupply()"))[:4]) {
		index = 0
	}
	if len(msg.Data) == 36 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("balanceOf(address)"))[:4]) {
		index = 1
	}
	if index >= 0 {
		m.reads[index]++
		v := byte(7)
		if m.reads[index] == 2 && ((index == 0 && m.drift == "supply") || (index == 1 && m.drift == "balance")) {
			v = 8
		}
		return common.LeftPadBytes([]byte{v}, 32), nil
	}
	return m.roleAuthorityMock.CallContract(ctx, msg, at)
}
func TestAuthority1108NonzeroERC20ValueConsistency(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	for _, policy := range []string{"owner", "role"} {
		for _, drift := range []string{"", "supply", "balance"} {
			t.Run(policy+"/"+drift, func(t *testing.T) {
				m := &nonzeroDrift1108{roleAuthorityMock: roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, drift: drift}
				if policy == "role" {
					m.owner = common.Address{}
				}
				var ev AuthorityEvidence
				var err error
				if policy == "owner" {
					ev, err = VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12)
				} else {
					ev, err = VerifyERC20Role(context.Background(), m, 31337, contract, signer, 12, role)
				}
				if drift == "" && (err != nil || ev.Mechanism == "") {
					t.Fatalf("stable nonzero values rejected: %v", err)
				}
				if drift != "" && (err == nil || !strings.Contains(err.Error(), "value changed") || ev.Mechanism != "") {
					t.Fatalf("nonzero drift accepted: %+v %v", ev, err)
				}
				if m.reads != [2]int{2, 2} && !(drift == "supply" && m.reads == [2]int{2, 1}) {
					t.Fatalf("unexpected reads: %v", m.reads)
				}
			})
		}
	}
}
