package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2568: all populated asset identity fields must match the original
// durable reservation; an unsuccessful ACK cannot consume its signed state.
func TestAck2568RejectsContradictoryAssetIdentity(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*domain.Transaction)
		want   string
	}{
		{"symbol", func(tx *domain.Transaction) { tx.TokenSymbol = "NOT-RESERVED" }, "symbol"},
		{"type", func(tx *domain.Transaction) {
			if tx.TokenType == domain.TokenTypeNative {
				tx.TokenType = domain.TokenTypeERC20
			} else {
				tx.TokenType = domain.TokenTypeNative
			}
		}, "type"},
		{"contract", func(tx *domain.Transaction) {
			tx.TokenAddress = common.HexToAddress("0x1234567890123456789012345678901234567890")
		}, "address"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			claim := testClaim("ack2568")
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC().Add(-time.Second)
			tx := domain.Transaction{Hash: common.HexToHash("0x2568"), Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
			tc.mutate(&tx)
			if err := s.Ack(ctx, claim.ID, tx); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %s rejection: %v", tc.want, err)
			}
			var status string
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", claim.ID).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("status=%s err=%v", status, err)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM transactions WHERE request_id=?", claim.ID).Scan(&count); err != nil || count != 0 {
				t.Fatalf("count=%d err=%v", count, err)
			}
			tx.TokenSymbol = ""
			tx.TokenType = ""
			tx.TokenAddress = common.Address{}
			if err := s.Ack(ctx, claim.ID, tx); err != nil {
				t.Fatalf("recovery ACK: %v", err)
			}
		})
	}
}

// Iter2569: fully populated matching asset metadata remains accepted; the
// fail-closed comparison must not accidentally reject the canonical sender.
func TestAck2569AcceptsMatchingAssetIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("ack2569")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueBatch(ctx, 1); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Add(-time.Second)
	tx := domain.Transaction{Hash: common.HexToHash("0x2569"), Status: domain.ClaimStatusSent,
		TokenSymbol: claim.TokenSymbol, TokenType: claim.TokenType, TokenAddress: claim.TokenAddress,
		CreatedAt: now, UpdatedAt: now}
	if err := s.Ack(ctx, claim.ID, tx); err != nil {
		t.Fatalf("matching asset metadata rejected: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", claim.ID).Scan(&status); err != nil || status != "sent" {
		t.Fatalf("status=%s err=%v", status, err)
	}
}
