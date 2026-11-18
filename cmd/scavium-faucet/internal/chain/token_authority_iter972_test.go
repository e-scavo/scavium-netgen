package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
)

// The authority boundary must never panic on a missing context or return
// affirmative evidence when the final RPC response cancelled its caller.
type cancellingAuthority972 struct {
	authorityMock
	cancel context.CancelFunc
}

func (m cancellingAuthority972) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	result, err := m.authorityMock.CallContract(ctx, msg, at)
	if len(msg.Data) == 36 && msg.Data[0] == 0x70 && msg.Data[1] == 0xa0 {
		m.cancel()
	}
	return result, err
}
func TestAuthority972NilContextFailsClosed(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	rpc := authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}
	checks := []func() (AuthorityEvidence, error){
		func() (AuthorityEvidence, error) { return VerifyERC20Owner(nil, rpc, 31337, contract, signer, 12) },
		func() (AuthorityEvidence, error) {
			return VerifyERC20Role(nil, rpc, 31337, contract, signer, 12, common.HexToHash("0x01"))
		},
		func() (AuthorityEvidence, error) {
			return VerifyERC20Authority(nil, rpc, 31337, contract, signer, 12, common.Hash{})
		},
	}
	for i, check := range checks {
		ev, err := check()
		if err == nil || ev.Mechanism != "" {
			t.Fatalf("case %d returned authority: %+v %v", i, ev, err)
		}
	}
}
func TestAuthority972CancelAtLastMetadataRPCFailsClosed(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := cancellingAuthority972{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, cancel: cancel}
	ev, err := VerifyERC20Owner(ctx, rpc, 31337, contract, signer, 12)
	if !errors.Is(err, context.Canceled) || ev.Mechanism != "" {
		t.Fatalf("cancelled authority must fail closed: %+v %v", ev, err)
	}
}

// Iter973: cancellation during network identity must stop the verification
// before the next RPC call, even if the provider returns a plausible value.
type cancelChain973 struct {
	authorityMock
	cancel context.CancelFunc
	calls  int
}

func (m *cancelChain973) ChainID(ctx context.Context) (*big.Int, error) {
	m.calls++
	m.cancel()
	return big.NewInt(31337), nil
}
func (m *cancelChain973) BlockNumber(ctx context.Context) (uint64, error) {
	m.calls++
	return 100, nil
}
func TestAuthority973CancelChainIdentityStopsRPC(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &cancelChain973{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, cancel: cancel}
	ev, err := VerifyERC20Owner(ctx, rpc, 31337, contract, signer, 12)
	if !errors.Is(err, context.Canceled) || rpc.calls != 1 || ev.Mechanism != "" {
		t.Fatalf("must stop after first RPC: calls=%d evidence=%+v err=%v", rpc.calls, ev, err)
	}
}
