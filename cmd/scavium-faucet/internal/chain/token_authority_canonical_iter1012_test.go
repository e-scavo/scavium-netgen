package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type canonicalDrift1012 struct {
	authorityMock
	reads     int
	drift     bool
	malformed bool
}

func (m *canonicalDrift1012) HeaderByNumber(_ context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(m, &header6565, &err6565)
	m.reads++
	if m.malformed && m.reads == 2 {
		return &types.Header{Number: big.NewInt(1)}, nil
	}
	h := &types.Header{Number: new(big.Int).Set(n)}
	if m.drift && m.reads == 2 {
		h.Extra = []byte("reorg")
	}
	return h, nil
}
func TestAuthority1012CanonicalHashStableAndDrift(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, tc := range []struct {
		name                     string
		drift, malformed, reject bool
	}{
		{"stable", false, false, false}, {"same height different hash", true, false, true}, {"malformed final header", false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := &canonicalDrift1012{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, drift: tc.drift, malformed: tc.malformed}
			ev, err := VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12)
			if (err != nil) != tc.reject {
				t.Fatalf("evidence=%+v err=%v", ev, err)
			}
			if m.reads != map[bool]int{true: 2, false: 3}[tc.reject] {
				t.Fatalf("unexpected canonical reads, got %d", m.reads)
			}
			if tc.reject && ev.Mechanism != "" {
				t.Fatalf("positive evidence on drift: %+v", ev)
			}
			if !tc.reject && ev.BlockHash == (common.Hash{}) {
				t.Fatal("missing canonical hash in evidence")
			}
			if tc.drift && !strings.Contains(err.Error(), "canonical block changed") {
				t.Fatalf("unexpected drift error: %v", err)
			}
		})
	}
}
