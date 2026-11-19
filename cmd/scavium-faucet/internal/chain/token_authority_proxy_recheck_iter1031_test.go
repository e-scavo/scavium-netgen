package chain

import (
	"bytes"
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type proxyDrift1031 struct {
	authorityMock
	reads     map[common.Hash]int
	target    common.Hash
	malformed bool
	failed    bool
}

func (m *proxyDrift1031) StorageAt(ctx context.Context, addr common.Address, slot common.Hash, at *big.Int) ([]byte, error) {
	if m.reads == nil {
		m.reads = map[common.Hash]int{}
	}
	m.reads[slot]++
	if slot == m.target && m.reads[slot] > 1 {
		if m.failed {
			return nil, errors.New("RPC unavailable")
		}
		if m.malformed {
			return []byte{0}, nil
		}
		return common.LeftPadBytes([]byte{1}, 32), nil
	}
	return m.authorityMock.StorageAt(ctx, addr, slot, at)
}
func TestAuthority1031RejectsProxyStorageDrift(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	slots := []common.Hash{common.BigToHash(new(big.Int).Sub(crypto.Keccak256Hash([]byte("eip1967.proxy.implementation")).Big(), big.NewInt(1))), crypto.Keccak256Hash([]byte("PROXIABLE"))}
	for _, slot := range slots {
		for _, kind := range []string{"populated", "malformed", "error"} {
			for _, mode := range []string{"owner", "role", "combined"} {
				t.Run(slot.Hex()+"/"+kind+"/"+mode, func(t *testing.T) {
					m := &proxyDrift1031{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, target: slot, malformed: kind == "malformed", failed: kind == "error"}
					var err error
					switch mode {
					case "owner":
						_, err = VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12)
					case "combined":
						_, err = VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, role)
					case "role":
						_, err = VerifyERC20Role(context.Background(), &proxyRole1031{proxyDrift1031: m}, 31337, contract, signer, 12, role)
					}
					if err == nil || (!strings.Contains(err.Error(), "proxy") && !strings.Contains(err.Error(), "RPC unavailable")) {
						t.Fatalf("unexpected err=%v", err)
					}
					if m.reads[slot] != 2 {
						t.Fatalf("slot read count=%d", m.reads[slot])
					}
				})
			}
		}
	}
}

type proxyRole1031 struct{ *proxyDrift1031 }

func (m *proxyRole1031) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if len(msg.Data) == 36 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("supportsInterface(bytes4)"))[:4]) {
		out := make([]byte, 32)
		if !bytes.Equal(msg.Data[4:8], []byte{0xff, 0xff, 0xff, 0xff}) {
			out[31] = 1
		}
		return out, nil
	}
	if len(msg.Data) == 68 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte("hasRole(bytes32,address)"))[:4]) {
		out := make([]byte, 32)
		out[31] = 1
		return out, nil
	}
	return m.proxyDrift1031.authorityMock.CallContract(ctx, msg, at)
}

type ownerDrift1031 struct {
	authorityMock
	ownerReads int
}

func (m *ownerDrift1031) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if bytes.Equal(msg.Data, crypto.Keccak256([]byte("owner()"))[:4]) {
		m.ownerReads++
		if m.ownerReads > 1 {
			return common.LeftPadBytes(common.HexToAddress("0x3333333333333333333333333333333333333333").Bytes(), 32), nil
		}
	}
	return m.authorityMock.CallContract(ctx, msg, at)
}
func TestAuthority1031RejectsInconsistentOwner(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, combined := range []bool{false, true} {
		m := &ownerDrift1031{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}}
		var err error
		if combined {
			_, err = VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, common.Hash{})
		} else {
			_, err = VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12)
		}
		if err == nil || m.ownerReads != 2 {
			t.Fatalf("combined=%v reads=%d err=%v", combined, m.ownerReads, err)
		}
	}
}
