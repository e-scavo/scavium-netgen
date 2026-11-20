package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

// A combined policy must not skip the final ERC20 interface guard when the
// owner succeeds before its optional AccessControl fallback is consulted.
func TestAuthority1106CombinedOwnerFinalInterfaceGuard(t *testing.T) {
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	for _, kind := range []string{"", "supply", "balance"} {
		t.Run(map[string]string{"": "stable", "supply": "supply-drift", "balance": "balance-drift"}[kind], func(t *testing.T) {
			m := &interfaceDrift1104{authorityMock: authorityMock{chain: 31337, latest: 100, code: []byte{0x60}, owner: signer}, corrupt: kind}
			ev, err := VerifyERC20Authority(context.Background(), m, 31337, contract, signer, 12, common.HexToHash("0x01"))
			if kind == "" {
				if err != nil || ev.Mechanism != "owner()" {
					t.Fatalf("stable owner rejected: %+v %v", ev, err)
				}
			} else if err == nil || ev.Mechanism != "" || !strings.Contains(err.Error(), "final ERC20") {
				t.Fatalf("combined owner drift authorized: %+v %v", ev, err)
			}
		})
	}
}
