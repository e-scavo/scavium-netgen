package worker

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWorker490TypedNilDependenciesRejectedBeforePayout(t *testing.T) {
	var nilQueue *fakeQueue
	var nilSender *fakeSender
	for _, tc := range []struct {
		name   string
		queue  domain.QueueStore
		sender domain.Sender
	}{
		{"queue", nilQueue, &fakeSender{}},
		{"sender", &fakeQueue{}, nilSender},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := New(tc.queue, tc.sender, DefaultConfig(), nil)
			if err := w.processBatch(context.Background()); err == nil {
				t.Fatal("accepted typed-nil dependency")
			}
			if err := w.Run(context.Background()); err == nil {
				t.Fatal("started worker with typed-nil dependency")
			}
		})
	}
}

func TestWorker491MalformedReservedClaimNeverReachesSender(t *testing.T) {
	huge := new(big.Int).Lsh(big.NewInt(1), 257)
	tests := []struct {
		name   string
		mutate func(*domain.Claim)
	}{
		{"missing-id", func(c *domain.Claim) { c.ID = "" }},
		{"missing-recipient", func(c *domain.Claim) { c.Address = common.Address{} }},
		{"missing-amount", func(c *domain.Claim) { c.AmountWei = nil }},
		{"zero-amount", func(c *domain.Claim) { c.AmountWei = big.NewInt(0) }},
		{"negative-amount", func(c *domain.Claim) { c.AmountWei = big.NewInt(-1) }},
		{"overflow-amount", func(c *domain.Claim) { c.AmountWei = huge }},
		{"unsupported-token", func(c *domain.Claim) { c.TokenType = "unknown" }},
		{"missing-erc20-contract", func(c *domain.Claim) { c.TokenType = domain.TokenTypeERC20 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := fakeClaim("reserved")
			tc.mutate(&c)
			q := &fakeQueue{claims: []domain.Claim{c, fakeClaim("next")}}
			sender := &fakeSender{}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "unsafe reserved payout") {
				t.Fatalf("unexpected result: %v", err)
			}
			if sender.calls != 0 || len(q.acked) != 0 || len(q.failed) != 0 || len(q.claims) != 1 {
				t.Fatalf("malformed reservation advanced: send=%d ack=%d fail=%d remaining=%d", sender.calls, len(q.acked), len(q.failed), len(q.claims))
			}
		})
	}
}
