package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestWalletChallenge1025RejectsFutureCreationAndMalformedPersistedRows(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	future := domain.WalletChallenge{ID: "future-1025", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now.Add(time.Hour), ExpiresAt: now.Add(2 * time.Hour)}
	if _, err := s.CreateWalletChallenge(ctx, future); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		clock time.Time
	}{
		{"caller-now", now}, {"caller-future", now.Add(90 * time.Minute)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.GetWalletChallenge(ctx, future.ID, owner, tc.clock); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("read: %v", err)
			}
			if _, err := s.ConsumeWalletChallenge(ctx, future.ID, owner, tc.clock); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("consume: %v", err)
			}
		})
	}
	valid := domain.WalletChallenge{ID: "corrupt-1025", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour)}
	if _, err := s.CreateWalletChallenge(ctx, valid); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, field, value string }{
		{"empty-nonce", "nonce", " "},
		{"empty-message", "message", " "},
		{"inverted-times", "created_at", formatTime(now.Add(2 * time.Hour))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, "UPDATE wallet_challenges SET "+tc.field+"=? WHERE id=?", tc.value, valid.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.GetWalletChallenge(ctx, valid.ID, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("read: %v", err)
			}
			if _, err := s.ConsumeWalletChallenge(ctx, valid.ID, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("consume: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE wallet_challenges SET nonce=?, message=?, created_at=? WHERE id=?", valid.Nonce, valid.Message, formatTime(valid.CreatedAt), valid.ID); err != nil {
				t.Fatal(err)
			}
		})
	}
	if _, err := s.GetWalletChallenge(ctx, valid.ID, owner, now); err != nil {
		t.Fatalf("valid read: %v", err)
	}
	if _, err := s.ConsumeWalletChallenge(ctx, valid.ID, owner, now); err != nil {
		t.Fatalf("valid consume: %v", err)
	}
}
