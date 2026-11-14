package faucet

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type ownerProofStore51 struct {
	domain.ClaimStore
	challenge domain.WalletChallenge
	consumed  int
}

func (s *ownerProofStore51) CreateWalletChallenge(_ context.Context, c domain.WalletChallenge) (domain.WalletChallenge, error) {
	s.challenge = c
	return c, nil
}
func (s *ownerProofStore51) GetWalletChallenge(_ context.Context, id string, address common.Address, now time.Time) (domain.WalletChallenge, error) {
	if s.challenge.ID != id || s.challenge.Address != address || s.consumed > 0 || !now.Before(s.challenge.ExpiresAt) {
		return domain.WalletChallenge{}, domain.ErrWalletChallengeInvalid
	}
	return s.challenge, nil
}
func (s *ownerProofStore51) ConsumeWalletChallenge(ctx context.Context, id string, address common.Address, now time.Time) (domain.WalletChallenge, error) {
	c, err := s.GetWalletChallenge(ctx, id, address, now)
	if err != nil {
		return c, err
	}
	s.consumed++
	return c, nil
}
func TestPersistentOwnerWalletProofConsumesOnceIter51(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	store := &ownerProofStore51{}
	svc := NewPersistentReadServiceWithClock(config.Config{}, store, nil, nil, func() time.Time { return now })
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	sig := "0x" + common.Bytes2Hex(signature)
	if err := svc.VerifyWalletProof(context.Background(), address, "", ""); err == nil || !strings.Contains(err.Error(), "wallet_proof_incomplete") {
		t.Fatalf("empty proof should be rejected: %v", err)
	}
	if store.consumed != 0 {
		t.Fatal("empty proof consumed challenge")
	}
	if err := svc.VerifyWalletProof(context.Background(), address, challenge.ID, "0x00"); err == nil {
		t.Fatal("invalid signature accepted")
	}
	if store.consumed != 0 {
		t.Fatal("invalid signature consumed challenge")
	}
	if err := svc.VerifyWalletProof(context.Background(), address, challenge.ID, sig); err != nil {
		t.Fatal(err)
	}
	if store.consumed != 1 {
		t.Fatalf("consume count = %d, want 1", store.consumed)
	}
	if err := svc.VerifyWalletProof(context.Background(), address, challenge.ID, sig); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("replay should be rejected: %v", err)
	}
	if store.consumed != 1 {
		t.Fatal("replay consumed twice")
	}
}
