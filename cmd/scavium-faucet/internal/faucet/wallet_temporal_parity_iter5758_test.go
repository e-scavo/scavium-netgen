package faucet

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
)

// A clock rewind must not make a challenge valid before its recorded issue
// instant. SQLite already requires now >= created_at; the in-memory writer
// and standalone verifier must enforce the same temporal boundaries.
func TestIter5758MemoryWalletChallengeCannotBeConsumedBeforeIssueTime(t *testing.T) {
	current := time.Now().UTC().Truncate(time.Second)
	issued := current
	svc := NewInMemoryReadServiceWithClock(testConfig(), func() time.Time { return current })
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	proof := "0x" + hex.EncodeToString(signature)
	current = issued.Add(-time.Minute)
	if _, err := svc.getWalletChallenge(challenge.ID, address); err == nil {
		t.Fatal("read exposed a wallet challenge before issuance")
	}
	err = svc.VerifyWalletProof(context.Background(), address, challenge.ID, proof)
	if !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("pre-issue standalone proof consumed: %v", err)
	}
	current = issued.Add(time.Second)
	if _, err := svc.getWalletChallenge(challenge.ID, address); err != nil {
		t.Fatalf("denied premature verification consumed valid proof: %v", err)
	}
	if err := svc.VerifyWalletProof(context.Background(), address, challenge.ID, proof); err != nil {
		t.Fatalf("valid issued challenge rejected: %v", err)
	}
	if err := svc.VerifyWalletProof(context.Background(), address, challenge.ID, proof); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("consumed proof accepted again: %v", err)
	}
}

func TestIter5759MemoryWalletChallengeRejectsInvalidChronology(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	svc := NewInMemoryReadServiceWithClock(testConfig(), func() time.Time { return now })
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)
	ch, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: addr})
	if err != nil {
		t.Fatal(err)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	svc.mu.Lock()
	broken := svc.walletChallenges[ch.ID]
	broken.CreatedAt = now.Add(time.Second)
	broken.ExpiresAt = now.Add(5 * time.Minute)
	svc.walletChallenges[ch.ID] = broken
	svc.mu.Unlock()
	if err := svc.VerifyWalletProof(context.Background(), addr, ch.ID, "0x"+hex.EncodeToString(signature)); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("corrupt future issue instant accepted: %v", err)
	}
}
