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

func TestGetWalletChallenge1022RejectsExpiredDespiteCallerClock(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	past := time.Now().UTC().Add(-10 * time.Minute)
	ch := faucet.WalletChallenge{ID: "read-expired-1022", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: past, ExpiresAt: past.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(context.Background(), ch); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetWalletChallenge(context.Background(), ch.ID, owner, past.Add(time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("expired read accepted: %v", err)
	}
	var consumed any
	if err := s.db.QueryRowContext(context.Background(), "SELECT consumed_at FROM wallet_challenges WHERE id=?", ch.ID).Scan(&consumed); err != nil {
		t.Fatal(err)
	}
	if consumed != nil {
		t.Fatalf("read mutated challenge: %v", consumed)
	}
}

func TestGetWalletChallenge1022FreshAndInvalidInputs(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	now := time.Now().UTC()
	ch := faucet.WalletChallenge{ID: "read-fresh-1022", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(context.Background(), ch); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetWalletChallenge(context.Background(), ch.ID, owner, now); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetWalletChallenge(context.Background(), ch.ID, owner, now.Add(6*time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("future caller clock accepted: %v", err)
	}
	if _, err := s.GetWalletChallenge(nil, ch.ID, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("nil context: %v", err)
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.GetWalletChallenge(canceled, ch.ID, owner, now); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context: %v", err)
	}
	var nilStore *Store
	if _, err := nilStore.GetWalletChallenge(context.Background(), ch.ID, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("nil store: %v", err)
	}
}
