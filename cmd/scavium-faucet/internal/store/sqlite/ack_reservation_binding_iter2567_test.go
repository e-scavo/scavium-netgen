package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2567: direct durable ACK must reject contradictory submission metadata
// without transitioning the claim or persisting a transaction. A corrected
// ACK remains possible on the same reservation.
func TestAck2567RejectsContradictoryReservationMetadata(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*domain.Transaction)
		want   string
	}{
		{"recipient", func(tx *domain.Transaction) {
			tx.To = common.HexToAddress("0x1234567890123456789012345678901234567890")
		}, "recipient"},
		{"token", func(tx *domain.Transaction) { tx.TokenID = "unrelated-token" }, "token"},
		{"amount", func(tx *domain.Transaction) { tx.ValueWei = big.NewInt(987654321) }, "amount"},
		{"decimals", func(tx *domain.Transaction) { tx.TokenDecimals = 255 }, "decimals"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			claim := testClaim("ack2567")
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC().Add(-time.Second)
			tx := domain.Transaction{Hash: common.HexToHash("0x2567"), Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
			tc.mutate(&tx)
			if err := s.Ack(ctx, claim.ID, tx); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s rejection: %v", tc.want, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", claim.ID).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("status=%q err=%v", status, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM transactions WHERE request_id=?", claim.ID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("transactions=%d err=%v", count, err)
			}
			tx.To = common.Address{}
			tx.TokenID = ""
			tx.ValueWei = nil
			tx.TokenDecimals = 0
			if err := s.Ack(ctx, claim.ID, tx); err != nil {
				t.Fatalf("corrected ACK: %v", err)
			}
		})
	}
}
