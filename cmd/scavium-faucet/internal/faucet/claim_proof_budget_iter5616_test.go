package faucet

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
)

// A quota-denied claim cannot consume a one-use proof or bind its idempotency
// key. Reusing the same signed proof for a different affordable asset is safe.
func TestIter5616InMemoryBudgetDenialDoesNotBurnWalletProof(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DefaultTokenID = "small"
	cfg.Tokens = []config.TokenConfig{
		{ID: "small", Symbol: "SM", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(5), DailyBudgetWei: big.NewInt(4)},
		{ID: "large", Symbol: "LG", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(2), DailyBudgetWei: big.NewInt(100)},
	}
	svc := NewInMemoryReadService(cfg)
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)
	challenge, err := svc.CreateWalletChallenge(ctx, WalletChallengeRequest{Address: addr})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	req := ClaimRequest{Address: addr, TokenID: "small", IdempotencyKey: "wallet-5616", WalletChallengeID: challenge.ID, WalletSignature: "0x" + hex.EncodeToString(sig)}
	_, err = svc.CreateClaim(ctx, req)
	if !errors.Is(err, ErrDailyBudgetExceeded) {
		t.Fatalf("expected insufficient quota: %v", err)
	}
	if len(svc.claimIDsByIdem) != 0 || len(svc.claimsByID) != 0 || svc.walletChallenges[challenge.ID].ConsumedAt != nil {
		t.Fatal("quota-denied wallet proof left a committed side effect")
	}
	req.TokenID = "large"
	claim, err := svc.CreateClaim(ctx, req)
	if err != nil || claim.TokenID != "large" {
		t.Fatalf("valid alternative payout should still use proof: %+v %v", claim, err)
	}
	if svc.walletChallenges[challenge.ID].ConsumedAt == nil {
		t.Fatal("successful claim did not consume proof")
	}
}

func TestIter5617LegacyFallbackIdempotencyStaysBoundToRealFirstToken(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.DefaultTokenID = ""
	cfg.CooldownSeconds = 0
	cfg.Tokens = []config.TokenConfig{
		{ID: "first", Symbol: "FST", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(3)},
		{ID: "second", Symbol: "SND", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(3)},
	}
	for _, persistent := range []bool{false, true} {
		name := "memory"
		if persistent {
			name = "sqlite"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			var svc ReadService
			if persistent {
				db := openPersistentTestStore(t, "")
				defer db.Close()
				svc = newPersistentTestService(t, db, cfg, persistentTestNow())
			} else {
				svc = NewInMemoryReadService(cfg)
			}
			addr := persistentTestAddress()
			initial, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, IdempotencyKey: "legacy-5617"})
			if err != nil {
				t.Fatal(err)
			}
			replay, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, IdempotencyKey: "legacy-5617"})
			if err != nil || initial.ID != replay.ID || initial.TokenID != "first" {
				t.Fatalf("legacy idempotent retry: first=%+v retry=%+v err=%v", initial, replay, err)
			}
			_, err = svc.CreateClaim(ctx, ClaimRequest{Address: addr, TokenID: "second", IdempotencyKey: "legacy-5617"})
			if !errors.Is(err, ErrClaimRejected) {
				t.Fatalf("idempotency key switched asset: %v", err)
			}
		})
	}
}
