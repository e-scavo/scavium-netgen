package chain

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type interfaceDrift1104 struct {
	authorityMock
	supplyReads  int
	balanceReads int
	corrupt      string
	failRPC      bool
}

func (m *interfaceDrift1104) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if bytes.Equal(msg.Data, crypto.Keccak256([]byte("totalSupply()"))[:4]) {
		m.supplyReads++
		if m.supplyReads >= 2 && m.corrupt == "supply" {
			if m.failRPC {
				return nil, errors.New("backend switched")
			}
			return []byte{1}, nil
		}
	}
	if len(msg.Data) == 36 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("balanceOf(address)"))[:4]) {
		m.balanceReads++
		if m.balanceReads >= 2 && m.corrupt == "balance" {
			if m.failRPC {
				return nil, errors.New("backend switched")
			}
			return []byte{1}, nil
		}
	}
	return m.authorityMock.CallContract(ctx, msg, at)
}
func TestAuthority1104FinalERC20InterfaceDrift(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, kind := range []string{"", "supply", "balance"} {
		for _, rpcErr := range []bool{false, true} {
			if kind == "" && rpcErr {
				continue
			}
			t.Run(kind+map[bool]string{true: "-rpc", false: "-abi"}[rpcErr], func(t *testing.T) {
				m := &interfaceDrift1104{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, corrupt: kind, failRPC: rpcErr}
				ev, err := VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12)
				if m.supplyReads != 2 || m.balanceReads != map[bool]int{true: 1, false: 2}[kind == "supply"] {
					t.Fatalf("unexpected reads supply=%d balance=%d", m.supplyReads, m.balanceReads)
				}
				if kind == "" {
					if err != nil || ev.Mechanism != "owner()" {
						t.Fatalf("stable rejected: %+v %v", ev, err)
					}
					return
				}
				if err == nil || ev.Mechanism != "" || !strings.Contains(err.Error(), "final ERC20") {
					t.Fatalf("drift authorized: %+v %v", ev, err)
				}
			})
		}
	}
}
