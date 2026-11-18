package chain

import (
	"bytes"
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"testing"
)

type cancelMetadata976 struct {
	authorityMock
	cancel context.CancelFunc
	target string
	calls  []string
}

func (m *cancelMetadata976) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	for _, method := range []string{"name()", "symbol()", "decimals()", "totalSupply()", "owner()"} {
		if len(msg.Data) >= 4 && bytes.Equal(msg.Data[:4], crypto.Keccak256([]byte(method))[:4]) {
			m.calls = append(m.calls, method)
			out, err := m.authorityMock.CallContract(ctx, msg, at)
			if method == m.target {
				m.cancel()
			}
			return out, err
		}
	}
	return m.authorityMock.CallContract(ctx, msg, at)
}
func TestAuthority976MetadataCancellationStopsNextRPC(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, tc := range []struct {
		target string
		count  int
	}{{"name()", 1}, {"symbol()", 2}, {"decimals()", 3}} {
		t.Run(tc.target, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			rpc := &cancelMetadata976{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, cancel: cancel, target: tc.target}
			evidence, err := VerifyERC20Owner(ctx, rpc, 31337, contract, signer, 12)
			if !errors.Is(err, context.Canceled) || evidence.Mechanism != "" || len(rpc.calls) != tc.count {
				t.Fatalf("calls=%v evidence=%+v err=%v", rpc.calls, evidence, err)
			}
		})
	}
}
