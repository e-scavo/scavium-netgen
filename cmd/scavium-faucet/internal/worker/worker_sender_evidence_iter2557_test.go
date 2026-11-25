package worker

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type evidenceSender2557 struct {
	result domain.Transaction
	calls  int
}

func (s *evidenceSender2557) Send(_ context.Context, _ domain.Claim) (domain.Transaction, error) {
	s.calls++
	return s.result, nil
}

func TestWorker2557RejectsContradictoryPostBroadcastEvidence(t *testing.T) {
	claim := fakeClaim("evidence2557")
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Transaction)
	}{
		{"recipient", func(tx *domain.Transaction) {
			tx.To = common.HexToAddress("0x00000000000000000000000000000000000000ff")
		}},
		{"amount", func(tx *domain.Transaction) { tx.ValueWei = big.NewInt(999999999) }},
		{"token", func(tx *domain.Transaction) { tx.TokenType = domain.TokenTypeERC20 }},
		{"tokenAddress", func(tx *domain.Transaction) {
			tx.TokenAddress = common.HexToAddress("0x00000000000000000000000000000000000000ff")
		}},
		{"tokenID", func(tx *domain.Transaction) { tx.TokenID = "foreign-token" }},
		{"tokenSymbol", func(tx *domain.Transaction) { tx.TokenSymbol = "foreign" }},
		{"decimals", func(tx *domain.Transaction) { tx.TokenDecimals = 255 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &fakeQueue{claims: []domain.Claim{claim}}
			tx := domain.Transaction{Hash: common.HexToHash("0x2557")}
			tc.mutate(&tx)
			sender := &evidenceSender2557{result: tx}
			err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background())
			if err == nil || !strings.Contains(err.Error(), "evidence mismatch") {
				t.Fatalf("expected fail-closed mismatch: %v", err)
			}
			if sender.calls != 1 || len(q.acked) != 0 || len(q.failed) != 0 {
				t.Fatalf("unsafe post-broadcast transition: sends=%d ack=%v fail=%v", sender.calls, q.acked, q.failed)
			}
		})
	}
}
func TestWorker2558AcceptsConsistentAndLegacySenderEvidence(t *testing.T) {
	for _, legacy := range []bool{false, true} {
		claim := fakeClaim("consistent2558")
		tx := domain.Transaction{Hash: common.HexToHash("0x2558")}
		if !legacy {
			tx.To = claim.Address
			tx.ValueWei = new(big.Int).Set(claim.AmountWei)
			tx.TokenType = claim.TokenType
			tx.TokenID = claim.TokenID
			tx.TokenSymbol = claim.TokenSymbol
			tx.TokenAddress = claim.TokenAddress
			tx.TokenDecimals = claim.TokenDecimals
		}
		q := &fakeQueue{claims: []domain.Claim{claim}}
		sender := &evidenceSender2557{result: tx}
		if err := New(q, sender, DefaultConfig(), nil).processBatch(context.Background()); err != nil {
			t.Fatalf("legacy=%v: %v", legacy, err)
		}
		if len(q.acked) != 1 || len(q.failed) != 0 {
			t.Fatalf("legacy=%v ack=%v fail=%v", legacy, q.acked, q.failed)
		}
	}
}
