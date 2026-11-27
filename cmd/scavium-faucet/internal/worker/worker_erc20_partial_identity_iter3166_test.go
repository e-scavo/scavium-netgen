package worker

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A partially populated ERC20 sender result is not hash-only evidence.
// An explicit contract or token metadata must make zero decimals comparable.
func TestWorker3166PartialERC20IdentityZeroDecimals(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		contract, id, symbol bool
		reject               bool
	}{
		{"contract-only", true, false, false, true},
		{"token-id-only", false, true, false, true},
		{"symbol-only", false, false, true, true},
		{"hash-only-legacy", false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("partial-erc20-3166")
			claim.TokenType = domain.TokenTypeERC20
			claim.TokenDecimals = 18
			claim.TokenAddress = common.HexToAddress("0x0000000000000000000000000000000000000018")
			claim.TokenID = "TKN"
			claim.TokenSymbol = "TKN"
			tx := domain.Transaction{Hash: common.HexToHash("0x3166")}
			if tc.contract {
				tx.TokenAddress = claim.TokenAddress
			}
			if tc.id {
				tx.TokenID = claim.TokenID
			}
			if tc.symbol {
				tx.TokenSymbol = claim.TokenSymbol
			}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &evidenceSender2557{result: tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || !(strings.Contains(err.Error(), "token decimals differ") || strings.Contains(err.Error(), "missing contract")) || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe transition: err=%v ack=%v fail=%v", err, q.acked, q.failed)
				}
			} else if err != nil || len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("legacy transition: err=%v ack=%v fail=%v", err, q.acked, q.failed)
			}
			if sender.calls != 1 {
				t.Fatalf("sender calls=%d", sender.calls)
			}
		})
	}
}
