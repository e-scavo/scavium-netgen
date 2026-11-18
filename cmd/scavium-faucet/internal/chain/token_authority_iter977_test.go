package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type cancelOwner977 struct {
	authorityMock
	cancel     context.CancelFunc
	ownerCalls int
}

func (m *cancelOwner977) CallContract(ctx context.Context, msg ethereum.CallMsg, at *big.Int) ([]byte, error) {
	if len(msg.Data) == 4 && string(msg.Data) == string(crypto.Keccak256([]byte("owner()"))[:4]) {
		m.ownerCalls++
		result, err := m.authorityMock.CallContract(ctx, msg, at)
		m.cancel()
		return result, err
	}
	return m.authorityMock.CallContract(ctx, msg, at)
}
func TestAuthority977OwnerCancellationCannotAuthorize(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rpc := &cancelOwner977{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, cancel: cancel}
	ev, err := VerifyERC20Owner(ctx, rpc, 31337, contract, signer, 12)
	if !errors.Is(err, context.Canceled) || ev.Mechanism != "" || rpc.ownerCalls != 1 {
		t.Fatalf("ev=%+v err=%v calls=%d", ev, err, rpc.ownerCalls)
	}
}
