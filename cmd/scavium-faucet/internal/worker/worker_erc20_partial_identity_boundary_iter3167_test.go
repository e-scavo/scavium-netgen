package worker

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A zero-decimal token is valid. Partial metadata must accept an exact zero
// match while rejecting nonzero precision, and must not loosen native claims.
func TestWorker3167PartialERC20IdentityBoundary(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		claimType                 domain.TokenType
		claimDecimals, txDecimals int
		reject                    bool
	}{
		{"zero-to-zero", domain.TokenTypeERC20, 0, 0, false},
		{"six-to-six", domain.TokenTypeERC20, 6, 6, false},
		{"six-to-zero", domain.TokenTypeERC20, 6, 0, true},
		{"zero-to-six", domain.TokenTypeERC20, 0, 6, true},
		{"native-with-erc20-contract", domain.TokenTypeNative, 0, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("partial-erc20-boundary-3167")
			claim.TokenType = tc.claimType
			claim.TokenDecimals = tc.claimDecimals
			contract := common.HexToAddress("0x0000000000000000000000000000000000000018")
			if tc.claimType == domain.TokenTypeERC20 {
				claim.TokenAddress = contract
			}
			tx := domain.Transaction{Hash: common.HexToHash("0x3167"), TokenAddress: contract, TokenDecimals: tc.txDecimals}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &evidenceSender2557{result: tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe transition: err=%v ack=%v fail=%v", err, q.acked, q.failed)
				}
				if !strings.Contains(err.Error(), "mismatch") {
					t.Fatalf("missing reconciliation cause: %v", err)
				}
			} else if err != nil || len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("valid transition: err=%v ack=%v fail=%v", err, q.acked, q.failed)
			}
		})
	}
}
