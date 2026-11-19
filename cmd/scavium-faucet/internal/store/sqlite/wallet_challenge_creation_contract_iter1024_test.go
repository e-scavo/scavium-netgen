package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWalletChallenge1024RejectsMalformedCreationWithoutWrites(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	now := time.Now().UTC()
	base := domain.WalletChallenge{ID: "create-1024", Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), Nonce: "nonce", Message: "message", CreatedAt: now, ExpiresAt: now.Add(time.Minute)}
	consumed := now
	cases := []struct {
		name   string
		change func(*domain.WalletChallenge)
	}{
		{"empty-id", func(c *domain.WalletChallenge) { c.ID = "  " }},
		{"empty-nonce", func(c *domain.WalletChallenge) { c.Nonce = " " }},
		{"empty-message", func(c *domain.WalletChallenge) { c.Message = " " }},
		{"zero-address", func(c *domain.WalletChallenge) { c.Address = common.Address{} }},
		{"missing-created", func(c *domain.WalletChallenge) { c.CreatedAt = time.Time{} }},
		{"missing-expiry", func(c *domain.WalletChallenge) { c.ExpiresAt = time.Time{} }},
		{"inverted-expiry", func(c *domain.WalletChallenge) { c.ExpiresAt = now.Add(-time.Second) }},
		{"equal-expiry", func(c *domain.WalletChallenge) { c.ExpiresAt = now }},
		{"already-consumed", func(c *domain.WalletChallenge) { c.ConsumedAt = &consumed }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := base
			tc.change(&c)
			if _, err := s.CreateWalletChallenge(context.Background(), c); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("expected invalid, got %v", err)
			}
		})
	}
	var count int
	if err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM wallet_challenges").Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid challenges persisted: %d", count)
	}
	if _, err := s.CreateWalletChallenge(context.Background(), base); err != nil {
		t.Fatalf("valid challenge: %v", err)
	}
	if _, err := s.GetWalletChallenge(context.Background(), base.ID, base.Address, now); err != nil {
		t.Fatalf("valid challenge unreadable: %v", err)
	}
}
