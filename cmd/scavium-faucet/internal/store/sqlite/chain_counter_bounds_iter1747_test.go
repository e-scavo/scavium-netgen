package sqlite

import (
	"context"
	"math"
	"math/big"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestAck1747RejectsUnrepresentableChainCountersAtomically(t *testing.T) {
	for _, tc := range []struct {
		name       string
		block, gas uint64
	}{
		{"block", math.MaxUint64, 0}, {"gas", 0, math.MaxUint64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateClaim(ctx, testClaim("ack1747")); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			tx := domain.Transaction{Hash: common.HexToHash("0x1747"), ValueWei: big.NewInt(1), Status: domain.ClaimStatusSent, BlockNumber: tc.block, GasUsed: tc.gas, CreatedAt: now, UpdatedAt: now}
			if err := s.Ack(ctx, "ack1747", tx); err == nil || !strings.Contains(err.Error(), "SQLite int64") {
				t.Fatalf("expected explicit bound rejection, got %v", err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='ack1747'`).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("status=%q err=%v", status, err)
			}
			var n int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='ack1747'`).Scan(&n); err != nil || n != 0 {
				t.Fatalf("transactions=%d err=%v", n, err)
			}
		})
	}
}

func TestConfirm1748RejectsUnrepresentableChainCountersAtomically(t *testing.T) {
	for _, tc := range []struct {
		name       string
		block, gas uint64
	}{
		{"block", math.MaxUint64, 1}, {"gas", 1, math.MaxUint64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.CreateClaim(ctx, testClaim("confirm1748")); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			tx := domain.Transaction{Hash: common.HexToHash("0x1748"), ValueWei: big.NewInt(42), Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
			if err := s.Ack(ctx, "confirm1748", tx); err != nil {
				t.Fatal(err)
			}
			if err := s.ConfirmTransaction(ctx, "confirm1748", tc.block, tc.gas); err == nil || !strings.Contains(err.Error(), "SQLite int64") {
				t.Fatalf("expected explicit bound rejection, got %v", err)
			}
			var claimStatus, txStatus string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='confirm1748'`).Scan(&claimStatus); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM transactions WHERE request_id='confirm1748'`).Scan(&txStatus); err != nil {
				t.Fatal(err)
			}
			if claimStatus != "sent" || txStatus != "sent" {
				t.Fatalf("claim=%q transaction=%q", claimStatus, txStatus)
			}
		})
	}
}
