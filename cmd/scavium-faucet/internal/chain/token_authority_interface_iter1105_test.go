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

type roleInterfaceDrift1105 struct {
	*roleAuthorityMock
	reads   int
	corrupt bool
}

func (m *roleInterfaceDrift1105) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if bytes.Equal(msg.Data, crypto.Keccak256([]byte("totalSupply()"))[:4]) {
		m.reads++
		if m.corrupt && m.reads >= 2 {
			return []byte{0x01}, nil
		}
	}
	return m.roleAuthorityMock.CallContract(ctx, msg, at)
}
func TestAuthority1105RoleAndCombinedInterfaceRecheck(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	for _, combined := range []bool{false, true} {
		for _, drift := range []bool{false, true} {
			t.Run(map[bool]string{true: "combined", false: "role"}[combined]+map[bool]string{true: "-drift", false: "-stable"}[drift], func(t *testing.T) {
				m := &roleInterfaceDrift1105{roleAuthorityMock: &roleAuthorityMock{
					authorityMock:     authorityMock{chain: 31337, latest: 100, code: []byte{0x60}},
					interfaceResponse: roleBool(1), roleResponse: roleBool(1),
				}, corrupt: drift}
				var ev AuthorityEvidence
				var err error
				if combined {
					ev, err = VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
				} else {
					ev, err = VerifyERC20Role(context.Background(), m, 31337, contract, signer, 12, role)
				}
				if m.reads != 2 {
					t.Fatalf("ERC20 supply not checked twice: %d", m.reads)
				}
				if drift {
					if err == nil || ev.Mechanism != "" || !strings.Contains(err.Error(), "final ERC20") {
						t.Fatalf("drift authorized: %+v %v", ev, err)
					}
				} else if err != nil || !strings.HasPrefix(ev.Mechanism, "access_control:") {
					t.Fatalf("stable rejected: %+v %v", ev, err)
				}
			})
		}
	}
}
