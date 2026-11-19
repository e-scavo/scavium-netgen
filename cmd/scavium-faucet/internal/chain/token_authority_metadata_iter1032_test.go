package chain

import (
	"bytes"
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"strings"
	"testing"
)

type metadataDrift1032 struct {
	authorityMock
	method string
	reads  int
	fail   bool
}

func (m *metadataDrift1032) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if len(msg.Data) >= 4 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte(m.method))[:4]) {
		m.reads++
		if m.reads == 2 {
			if m.fail {
				return nil, errors.New("RPC failure during final metadata check")
			}
			if m.method == "decimals()" {
				out := make([]byte, 32)
				out[31] = 17
				return out, nil
			}
			out := make([]byte, 96)
			out[31] = 32
			out[63] = 3
			copy(out[64:], "BAD")
			return out, nil
		}
	}
	return m.authorityMock.CallContract(ctx, msg, at)
}
func TestAuthority1032MetadataRecheckedBeforeEvidence(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, method := range []string{"name()", "symbol()", "decimals()"} {
		for _, fail := range []bool{false, true} {
			t.Run(method+map[bool]string{true: "/rpc", false: "/drift"}[fail], func(t *testing.T) {
				m := &metadataDrift1032{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, method: method, fail: fail}
				ev, err := VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12)
				if err == nil || ev.Mechanism != "" || m.reads != 2 {
					t.Fatalf("unsafe metadata evidence: %+v, err=%v, reads=%d", ev, err, m.reads)
				}
				if !strings.Contains(err.Error(), "final token") && !strings.Contains(err.Error(), "changed") {
					t.Fatalf("missing final metadata error: %v", err)
				}
			})
		}
	}
}
