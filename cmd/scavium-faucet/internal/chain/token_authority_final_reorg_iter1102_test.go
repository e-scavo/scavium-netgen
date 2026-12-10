package chain

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The canonical hash changes only after the earlier network recheck succeeds.
// A verifier that checks the header before metadata/grant but not afterward
// would return positive authority for a now-orphaned block.
type finalReorg1102 struct {
	authorityMock
	reads int
	drift bool
}

func (m *finalReorg1102) HeaderByNumber(_ context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(m, &header6565, &err6565)
	m.reads++
	h := &types.Header{Number: new(big.Int).Set(n)}
	if m.drift && m.reads >= 3 {
		h.Extra = []byte("reorg-after-grant")
	}
	return h, nil
}

type finalRoleReorg1102 struct {
	*roleAuthorityMock
	reads int
	drift bool
}

func (m *finalRoleReorg1102) HeaderByNumber(_ context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(m, &header6565, &err6565)
	m.reads++
	h := &types.Header{Number: new(big.Int).Set(n)}
	if m.drift && m.reads >= 3 {
		h.Extra = []byte("reorg-after-grant")
	}
	return h, nil
}

func TestAuthority1102RejectsReorgAfterFinalGrant(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	role := common.HexToHash("0x01")
	for _, drift := range []bool{false, true} {
		t.Run(map[bool]string{true: "reorg", false: "stable"}[drift], func(t *testing.T) {
			owner := &finalReorg1102{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, drift: drift}
			ev, err := VerifyERC20Owner(context.Background(), owner, 31337, contract, signer, 12)
			checkFinalReorg1102(t, ev, err, owner.reads, drift)
			owner = &finalReorg1102{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, drift: drift}
			ev, err = VerifyERC20Authority(context.Background(), owner, 31337, contract, signer, 12, common.Hash{})
			checkFinalReorg1102(t, ev, err, owner.reads, drift)
			r := &finalRoleReorg1102{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, drift: drift}
			ev, err = VerifyERC20Role(context.Background(), r, 31337, contract, signer, 12, role)
			checkFinalReorg1102(t, ev, err, r.reads, drift)
			r = &finalRoleReorg1102{roleAuthorityMock: &roleAuthorityMock{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}}, interfaceResponse: roleBool(1), roleResponse: roleBool(1)}, drift: drift}
			ev, err = VerifyERC20Authority(context.Background(), r, 31337, contract, signer, 12, role)
			checkFinalReorg1102(t, ev, err, r.reads, drift)
		})
	}
}
func checkFinalReorg1102(t *testing.T, ev AuthorityEvidence, err error, reads int, drift bool) {
	t.Helper()
	if reads < 3 {
		t.Fatalf("canonical block not rechecked after grant: reads=%d", reads)
	}
	if drift {
		if err == nil || ev.Mechanism != "" || !strings.Contains(err.Error(), "canonical block changed") {
			t.Fatalf("positive authority on reorg: ev=%+v err=%v", ev, err)
		}
	} else if err != nil || ev.Mechanism == "" {
		t.Fatalf("stable authority rejected: ev=%+v err=%v", ev, err)
	}
}
