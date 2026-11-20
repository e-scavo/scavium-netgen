package chain

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// A trusted endpoint can change after the first network consistency check.
// The final read must fail closed even if all contract calls were consistent.
type finalNetwork1103 struct {
	authorityMock
	calls int
	fail  bool
}

func (m *finalNetwork1103) ChainID(ctx context.Context) (*big.Int, error) {
	m.calls++
	if m.calls == 3 {
		if m.fail {
			return nil, errors.New("final network unavailable")
		}
		return big.NewInt(1), nil
	}
	return big.NewInt(m.chain), nil
}
func TestAuthority1103RejectsLateNetworkDriftAndOutage(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, outage := range []bool{false, true} {
		for _, combined := range []bool{false, true} {
			m := &finalNetwork1103{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, fail: outage}
			var ev AuthorityEvidence
			var err error
			if combined {
				ev, err = VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, common.Hash{})
			} else {
				ev, err = VerifyERC20Owner(context.Background(), m, 31337, contract, signer, 12)
			}
			if err == nil || ev.Mechanism != "" || m.calls != 3 {
				t.Fatalf("late network authority accepted: combined=%v outage=%v ev=%+v err=%v calls=%d", combined, outage, ev, err, m.calls)
			}
			if !strings.Contains(err.Error(), "final chain id") && !strings.Contains(err.Error(), "chain changed") {
				t.Fatalf("wrong final network error: %v", err)
			}
		}
	}
}
