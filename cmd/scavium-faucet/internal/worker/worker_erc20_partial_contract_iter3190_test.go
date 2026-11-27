package worker

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Impl26/3190-3192: explicit ERC20 metadata must bind the durable contract
// even when an adapter leaves TokenType empty. A truly hash-only historical
// sender remains supported. Ambiguous successful sends must not ACK or Fail.
func TestWorker3190PartialERC20EvidenceRequiresContract(t *testing.T) {
	for _, tc := range []struct {
		name            string
		tokenID, symbol string
		address         bool
		reject          bool
	}{
		{"token-id-without-contract", "token-3190", "", false, true},
		{"symbol-without-contract", "", "SCV", false, true},
		{"both-without-contract", "token-3190", "SCV", false, true},
		{"token-id-with-contract", "token-3190", "", true, false},
		{"symbol-with-contract", "", "SCV", true, false},
		{"hash-only", "", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("erc20-partial-3190")
			claim.TokenType = domain.TokenTypeERC20
			claim.TokenAddress = common.HexToAddress("0x0000000000000000000000000000000000003190")
			claim.TokenID = "token-3190"
			claim.TokenSymbol = "SCV"
			claim.TokenDecimals = 0
			tx := domain.Transaction{Hash: common.HexToHash("0x3190"), TokenID: tc.tokenID, TokenSymbol: tc.symbol}
			if tc.address {
				tx.TokenAddress = claim.TokenAddress
			}
			q := &fakeQueue{claims: []domain.Claim{claim}}
			sender := &evidenceSender2557{result: tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if tc.reject {
				if err == nil || !strings.Contains(err.Error(), "missing contract") || len(q.acked) != 0 || len(q.failed) != 0 {
					t.Fatalf("unsafe partial ERC20 ACK: err=%v ack=%v fail=%v", err, q.acked, q.failed)
				}
			} else if err != nil || len(q.acked) != 1 || len(q.failed) != 0 {
				t.Fatalf("expected compatible ACK: err=%v ack=%v fail=%v", err, q.acked, q.failed)
			}
			if sender.calls != 1 {
				t.Fatalf("expected exactly one broadcast, got %d", sender.calls)
			}
		})
	}
}
