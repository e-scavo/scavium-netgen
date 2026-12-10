package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type cancelFinalRoleHeader1118 struct {
	*roleAuthorityMock
	cancel context.CancelFunc
	reads  int
}

func (m *cancelFinalRoleHeader1118) HeaderByNumber(ctx context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(m, &header6565, &err6565)
	m.reads++
	if m.reads == 3 {
		m.cancel()
	}
	return m.roleAuthorityMock.HeaderByNumber(ctx, n)
}
func TestAuthority1118RoleFallbackCancelledDuringFinalCanonicalHeader(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	role := common.HexToHash("0x01")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := &cancelFinalRoleHeader1118{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60, 0x00}, owner: other}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, cancel: cancel}
	_, err := VerifyERC20Authority(ctx, m, 31337, contract, signer, 12, role)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v; reads=%d", err, m.reads)
	}
}
