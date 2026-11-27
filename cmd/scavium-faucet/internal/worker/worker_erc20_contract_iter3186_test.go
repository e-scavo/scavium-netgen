package worker

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3186-3187: an explicit ERC20 type without a contract is not
// sufficient post-broadcast evidence for a durable ACK. A hash-only legacy
// result remains supported, and a matching explicit contract is accepted.
func TestWorker3186ExplicitERC20MustBindContract(t *testing.T) {
	for _, tc := range []struct {
		name      string
		tokenType domain.TokenType
		contract  bool
		reject    bool
	}{
		{"explicit-missing-contract", domain.TokenTypeERC20, false, true},
		{"explicit-matching-contract", domain.TokenTypeERC20, true, false},
		{"legacy-hash-only", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("erc20-contract-3186")
			claim.TokenType = domain.TokenTypeERC20
			claim.TokenDecimals = 18
			claim.TokenAddress = common.HexToAddress("0x0000000000000000000000000000000000000018")
			tx := domain.Transaction{Hash: common.HexToHash("0x3186"), TokenType: tc.tokenType}
			if tc.contract {
				tx.TokenAddress = claim.TokenAddress
				tx.TokenDecimals = 18
			}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &evidenceSender2557{result: tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || !strings.Contains(err.Error(), "missing contract") || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe outcome: %v ack=%v fail=%v", err, q.acked, q.failed)
				}
			} else if err != nil || len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("expected ACK: %v ack=%v fail=%v", err, q.acked, q.failed)
			}
			if sender.calls != 1 {
				t.Fatalf("unexpected sends: %d", sender.calls)
			}
		})
	}
}
