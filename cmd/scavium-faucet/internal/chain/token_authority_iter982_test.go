package chain

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

// A typed-nil RPC interface must be rejected before any method invocation.
// A nil receiver intentionally panics if the boundary attempts an RPC.
type nilAuthority982 struct{ authorityMock }

func TestAuthority982TypedNilRPCFailsClosed(t *testing.T) {
	var rpc *nilAuthority982
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	checks := []struct {
		name string
		fn   func() (AuthorityEvidence, error)
	}{
		{"owner", func() (AuthorityEvidence, error) {
			return VerifyERC20Owner(context.Background(), rpc, 31337, contract, signer, 12)
		}},
		{"role", func() (AuthorityEvidence, error) {
			return VerifyERC20Role(context.Background(), rpc, 31337, contract, signer, 12, common.HexToHash("0x01"))
		}},
		{"fallback", func() (AuthorityEvidence, error) {
			return VerifyERC20Authority(context.Background(), rpc, 31337, contract, signer, 12, common.HexToHash("0x01"))
		}},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			ev, err := check.fn()
			if err == nil || !strings.Contains(err.Error(), "invalid authority verification inputs") || ev.Mechanism != "" {
				t.Fatalf("typed nil RPC authorized: %+v, %v", ev, err)
			}
		})
	}
}
