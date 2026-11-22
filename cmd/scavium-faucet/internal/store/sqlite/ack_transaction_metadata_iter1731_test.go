package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAck1731RejectsInvalidTransactionMetadataAtomically(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Transaction)
	}{
		{"negative-value", func(tx *domain.Transaction) { tx.ValueWei = big.NewInt(-1) }},
		{"oversized-uint256", func(tx *domain.Transaction) { tx.ValueWei = new(big.Int).Lsh(big.NewInt(1), 256) }},
		{"negative-token-decimals", func(tx *domain.Transaction) { tx.TokenDecimals = -1 }},
		{"oversized-token-decimals", func(tx *domain.Transaction) { tx.TokenDecimals = 256 }},
		{"failed-transaction-status", func(tx *domain.Transaction) { tx.Status = domain.ClaimStatusFailed }},
		{"confirmed-transaction-status", func(tx *domain.Transaction) { tx.Status = domain.ClaimStatusConfirmed }},
		{"reversed-chronology", func(tx *domain.Transaction) { tx.UpdatedAt = tx.CreatedAt.Add(-time.Second) }},
		{"future-created", func(tx *domain.Transaction) { tx.CreatedAt = time.Now().Add(24 * time.Hour).UTC() }},
		{"future-updated", func(tx *domain.Transaction) { tx.UpdatedAt = time.Now().Add(24 * time.Hour).UTC() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateClaim(ctx, testClaim("ack1731")); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			tx := domain.Transaction{Hash: common.HexToHash("0x1731"), ValueWei: big.NewInt(1), Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
			tc.mutate(&tx)
			if err := s.Ack(ctx, "ack1731", tx); err == nil {
				t.Fatal("invalid chain metadata accepted")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='ack1731'`).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("status=%q err=%v", status, err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='ack1731'`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("transactions=%d err=%v", n, err)
			}
		})
	}
}
