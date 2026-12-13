package faucet

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"github.com/ethereum/go-ethereum/common"
)

// A zero recipient would make a payout unclaimable and may burn real funds.
// This must be rejected before creating a queued claim or consuming a proof.
func TestClaim5536ZeroPayoutRecipientRejectedInBothServices(t *testing.T) {
	ctx := context.Background()
	t.Run("inmemory", func(t *testing.T) {
		s := NewInMemoryReadService(testConfig())
		got, err := s.CreateClaim(ctx, ClaimRequest{Address: common.Address{}, TokenID: "native", IdempotencyKey: "zero-5536"})
		if err == nil {
			t.Fatalf("unspendable claim accepted: %+v", got)
		}
		if !strings.Contains(strings.ToLower(err.Error()), "address") {
			t.Fatalf("unexpected classification: %v", err)
		}
		// The rejected idempotency key must be free for a corrected claim.
		valid := common.HexToAddress("0x1111111111111111111111111111111111111111")
		if _, err := s.CreateClaim(ctx, ClaimRequest{Address: valid, TokenID: "native", IdempotencyKey: "zero-5536"}); err != nil {
			t.Fatalf("corrected claim rejected: %v", err)
		}
	})
	t.Run("sqlite", func(t *testing.T) {
		db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "claim-5536.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		s := NewPersistentReadServiceWithClock(testConfig(), db, db, db, persistentTestNow)
		got, err := s.CreateClaim(ctx, ClaimRequest{Address: common.Address{}, TokenID: "native", IdempotencyKey: "zero-5536"})
		if err == nil {
			t.Fatalf("unspendable durable claim accepted: %+v", got)
		}
		if !strings.Contains(strings.ToLower(err.Error()), "address") {
			t.Fatalf("unexpected classification: %v", err)
		}
		valid := common.HexToAddress("0x1111111111111111111111111111111111111111")
		if _, err := s.CreateClaim(ctx, ClaimRequest{Address: valid, TokenID: "native", IdempotencyKey: "zero-5536"}); err != nil {
			t.Fatalf("corrected claim rejected: %v", err)
		}
	})
}
