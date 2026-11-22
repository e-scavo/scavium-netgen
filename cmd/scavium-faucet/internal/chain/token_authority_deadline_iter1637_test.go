package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1637: a cooperative trusted RPC that stalls on chain identity must
// honor the caller's deadline. The verifier must never emit authority evidence
// from a timed-out observation. This does not prove that an uncooperative RPC
// transport is forcibly terminated; transport-level timeouts remain separate.
type deadlineAuthority1637 struct {
	authorityMock
	calls int
}

func (m *deadlineAuthority1637) ChainID(ctx context.Context) (*big.Int, error) {
	m.calls++
	<-ctx.Done()
	return nil, ctx.Err()
}
func TestAuthority1637DeadlineDuringTrustedChainIDFailsClosed(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	rpc := &deadlineAuthority1637{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}}}
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	evidence, err := VerifyERC20Authority(ctx, rpc, 31337, contract, signer, 12, common.Hash{})
	if !errors.Is(err, context.DeadlineExceeded) || evidence.Mechanism != "" || rpc.calls != 1 {
		t.Fatalf("deadline must fail closed: evidence=%+v err=%v calls=%d", evidence, err, rpc.calls)
	}
}
