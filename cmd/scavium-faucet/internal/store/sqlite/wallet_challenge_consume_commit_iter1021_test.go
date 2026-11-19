package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestConsumeWalletChallenge1021RejectsStaleCallerTimeAndRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	old := now.Add(-10 * time.Minute)
	ch := faucet.WalletChallenge{ID: "consume-1021", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: old, ExpiresAt: old.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConsumeWalletChallenge(ctx, ch.ID, owner, old.Add(time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("expired challenge consumed: %v", err)
	}
	var consumed any
	if err := s.db.QueryRowContext(ctx, "SELECT consumed_at FROM wallet_challenges WHERE id=?", ch.ID).Scan(&consumed); err != nil {
		t.Fatal(err)
	}
	if consumed != nil {
		t.Fatalf("expired challenge marked consumed: %v", consumed)
	}
}

func TestConsumeWalletChallenge1021FreshChallengeStillWorks(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	ch := faucet.WalletChallenge{ID: "fresh-1021", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConsumeWalletChallenge(ctx, ch.ID, owner, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConsumeWalletChallenge(ctx, ch.ID, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("replay accepted: %v", err)
	}
}
