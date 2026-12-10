package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A non-cooperative RPC cancels the request during the final header read.
// A valid header must not be sufficient to return positive authority.
type cancelFinalHeader1117 struct {
	authorityMock
	cancel context.CancelFunc
	reads  int
}

func (m *cancelFinalHeader1117) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(m, &header6565, &err6565)
	m.reads++
	if m.reads == 3 {
		m.cancel()
	}
	return m.authorityMock.HeaderByNumber(ctx, n)
}
func TestAuthority1117CancellationDuringFinalCanonicalHeader(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := &cancelFinalHeader1117{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}, owner: signer}, cancel: cancel}
	_, err := VerifyERC20Authority(ctx, m, 31337, contract, signer, 12, common.Hash{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v; header reads=%d", err, m.reads)
	}
}
