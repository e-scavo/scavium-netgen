package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestWalletChallenge4560CanonicalReadConsume(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	addr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	c := domain.WalletChallenge{ID: "challenge4560", Address: addr, Nonce: "nonce4560", Message: "message4560", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)}
	if _, err := s.CreateWalletChallenge(ctx, c); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{" challenge4560", "challenge4560 ", "", " "} {
		if _, err := s.GetWalletChallenge(ctx, id, addr, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
			t.Fatalf("read alias %q: %v", id, err)
		}
		if _, err := s.ConsumeWalletChallenge(ctx, id, addr, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
			t.Fatalf("consume alias %q: %v", id, err)
		}
	}
	if _, err := s.GetWalletChallenge(ctx, c.ID, addr, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConsumeWalletChallenge(ctx, c.ID, addr, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ConsumeWalletChallenge(ctx, c.ID, addr, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("replay %v", err)
	}
}
