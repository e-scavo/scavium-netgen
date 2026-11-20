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

// A load-balanced RPC can return two well-formed but different uint256 values
// at the same pinned block. Both responses must not be accepted as evidence.
type valueDrift1107 struct {
	roleAuthorityMock
	supplyReads, balanceReads int
	drift                     string
}

func (m *valueDrift1107) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if bytes.Equal(msg.Data, crypto.Keccak256([]byte("totalSupply()"))[:4]) {
		m.supplyReads++
		if m.supplyReads == 2 && m.drift == "supply" {
			return common.LeftPadBytes([]byte{42}, 32), nil
		}
	}
	if len(msg.Data) == 36 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("balanceOf(address)"))[:4]) {
		m.balanceReads++
		if m.balanceReads == 2 && m.drift == "balance" {
			return common.LeftPadBytes([]byte{42}, 32), nil
		}
	}
	return m.roleAuthorityMock.CallContract(ctx, msg, at)
}
func TestAuthority1107RejectsWellFormedERC20ValueDrift(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	for _, policy := range []string{"owner", "combined-owner", "role", "combined-role"} {
		for _, drift := range []string{"", "supply", "balance"} {
			t.Run(policy+"/"+drift, func(t *testing.T) {
				m := &valueDrift1107{roleAuthorityMock: roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, drift: drift}
				if policy == "role" || policy == "combined-role" {
					m.owner = common.Address{}
				}
				var ev AuthorityEvidence
				var err error
				switch policy {
				case "owner":
					ev, err = VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12)
				case "combined-owner":
					ev, err = VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
				case "role":
					ev, err = VerifyERC20Role(context.Background(), m, 31337, contract, signer, 12, role)
				default:
					ev, err = VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
				}
				if drift == "" {
					if err != nil {
						t.Fatalf("stable response rejected: %v", err)
					}
					if ev.BlockHash == (common.Hash{}) {
						t.Fatal("missing canonical evidence")
					}
				} else if err == nil || !strings.Contains(err.Error(), "value changed") {
					t.Fatalf("accepted inconsistent %s value: %+v %v", drift, ev, err)
				}
			})
		}
	}
}
