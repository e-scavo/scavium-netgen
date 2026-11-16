package worker

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Iter498: a queue implementation returning a previously paid reservation
// must never cause another sender invocation, even if its status is queueable.
func TestWorker498RejectsExistingTransactionAndBadERC20Metadata(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"existing-hash", func(c *domain.Claim) { c.Transaction = &domain.Transaction{Hash: common.HexToHash("0x1234")} }},
		{"existing-empty-hash", func(c *domain.Claim) { c.Transaction = &domain.Transaction{} }},
		{"erc20-negative-decimals", func(c *domain.Claim) {
			c.TokenType = domain.TokenTypeERC20
			c.TokenAddress = common.HexToAddress("0x1234567890123456789012345678901234567890")
			c.TokenDecimals = -1
		}},
		{"erc20-overflow-decimals", func(c *domain.Claim) {
			c.TokenType = domain.TokenTypeERC20
			c.TokenAddress = common.HexToAddress("0x1234567890123456789012345678901234567890")
			c.TokenDecimals = 256
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			claim := fakeClaim("first")
			tc.mutate(&claim)
			q := &fakeQueue{claims: []domain.Claim{claim, fakeClaim("second")}}
			sender := &fakeSender{}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "unsafe reserved payout claim") {
				t.Fatalf("expected unsafe reservation, got %v", err)
			}
			if sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 || len(q.claims) != 1 {
				t.Fatalf("unsafe reservation processed: sends=%d ack=%d failed=%d queued=%d", sender.calls, len(q.acked), len(q.failed), len(q.claims))
			}
		})
	}
}
