package faucet

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// A server accepting public challenge requests must not permanently retain
// every expired nonce. Cleanup may be amortized, but must preserve active
// one-use challenges and never revive an expired challenge.
func TestIter5687InMemoryChallengeExpirationReclaimsState(t *testing.T) {
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	now := at
	svc := NewInMemoryReadServiceWithClock(testConfig(), func() time.Time { return now })
	ctx := context.Background()
	addr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	var expired string
	for i := 0; i < 64; i++ {
		ch, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: addr})
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			expired = ch.ID
		}
	}
	if len(svc.walletChallenges) != 64 {
		t.Fatalf("seed count: %d", len(svc.walletChallenges))
	}
	now = at.Add(walletChallengeTTL + time.Second)
	var last string
	for i := 0; i < 32; i++ {
		ch, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: addr})
		if err != nil {
			t.Fatal(err)
		}
		last = ch.ID
	}
	if len(svc.walletChallenges) != 32 {
		t.Fatalf("expired challenges retained: %d", len(svc.walletChallenges))
	}
	if _, ok := svc.walletChallenges[expired]; ok {
		t.Fatal("expired nonce not reclaimed")
	}
	if _, ok := svc.walletChallenges[last]; !ok {
		t.Fatal("active nonce removed")
	}
	if _, err := svc.getWalletChallenge(last, addr); err != nil {
		t.Fatalf("active challenge invalidated: %v", err)
	}
	if _, err := svc.getWalletChallenge(expired, addr); err == nil {
		t.Fatal("expired nonce resurrected")
	}
}

func TestIter5688InMemoryChallengeGCResistsClockRollback(t *testing.T) {
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	now := at
	svc := NewInMemoryReadServiceWithClock(testConfig(), func() time.Time { return now })
	ctx := context.Background()
	addr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	for i := 0; i < 31; i++ {
		if _, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: addr}); err != nil {
			t.Fatal(err)
		}
	}
	now = at.Add(-time.Hour)
	ch, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: addr})
	if err != nil {
		t.Fatal(err)
	}
	if len(svc.walletChallenges) != 32 {
		t.Fatalf("rollback removed future-valid challenges: %d", len(svc.walletChallenges))
	}
	if _, err := svc.getWalletChallenge(ch.ID, addr); err != nil {
		t.Fatalf("new challenge invalid: %v", err)
	}
}

// Cleanup is only storage hygiene: a still-valid signed challenge remains
// usable exactly once, including when its issuance crosses a GC threshold.
func TestIter5689InMemoryChallengeGCAllowsActiveProofOnce(t *testing.T) {
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	now := at
	cfg := testConfig()
	cfg.CooldownSeconds = 0
	svc := NewInMemoryReadServiceWithClock(cfg, func() time.Time { return now })
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)
	for i := 0; i < 31; i++ {
		if _, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: addr}); err != nil {
			t.Fatal(err)
		}
	}
	ch, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: addr})
	if err != nil {
		t.Fatal(err)
	}
	signed, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	req := ClaimRequest{Address: addr, IdempotencyKey: "wallet-5689", WalletChallengeID: ch.ID, WalletSignature: "0x" + hex.EncodeToString(signed)}
	created, err := svc.CreateClaim(ctx, req)
	if err != nil || created.ID == "" {
		t.Fatalf("active signed challenge lost: %+v %v", created, err)
	}
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, WalletChallengeID: ch.ID, WalletSignature: req.WalletSignature}); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("challenge reused: %v", err)
	}
	replay, err := svc.CreateClaim(ctx, req)
	if err != nil || replay.ID != created.ID {
		t.Fatalf("idempotent recovery failed: %+v %v", replay, err)
	}
}
