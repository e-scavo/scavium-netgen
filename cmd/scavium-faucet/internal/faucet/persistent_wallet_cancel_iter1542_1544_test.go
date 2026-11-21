package faucet

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type cancelWalletStore1543 struct {
	*ownerProofStore51
	cancel context.CancelFunc
}

func (s *cancelWalletStore1543) GetWalletChallenge(ctx context.Context, id string, address common.Address, now time.Time) (domain.WalletChallenge, error) {
	c, e := s.ownerProofStore51.GetWalletChallenge(ctx, id, address, now)
	s.cancel()
	return c, e
}

func TestIter1542CanceledOptionalProof(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	svc := NewPersistentReadServiceWithClock(config.Config{}, &ownerProofStore51{}, nil, nil, time.Now)
	_, err := svc.verifyClaimWalletProof(ctx, ClaimRequest{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled, got %v", err)
	}
}
func TestIter1543CanceledAfterChallengeRead(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	now := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &cancelWalletStore1543{ownerProofStore51: &ownerProofStore51{}, cancel: cancel}
	svc := NewPersistentReadServiceWithClock(config.Config{}, store, nil, nil, func() time.Time { return now })
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.verifyClaimWalletProof(ctx, ClaimRequest{Address: address, WalletChallengeID: challenge.ID, WalletSignature: "0x" + common.Bytes2Hex(sig)})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled, got %v", err)
	}
	if store.consumed != 0 {
		t.Fatalf("challenge consumed: %d", store.consumed)
	}
}
func TestIter1544CanceledDuringConsumeClock(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	now := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &ownerProofStore51{}
	calls := 0
	svc := NewPersistentReadServiceWithClock(config.Config{}, store, nil, nil, func() time.Time {
		calls++
		if calls == 4 {
			cancel()
		}
		return now
	})
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	// The proof lookup uses the clock; the following call occurs before Consume.
	calls = 2
	err = svc.VerifyWalletProof(ctx, address, challenge.ID, "0x"+common.Bytes2Hex(sig))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled, got %v (clock calls %d)", err, calls)
	}
	if store.consumed != 0 {
		t.Fatalf("challenge consumed: %d", store.consumed)
	}
}
