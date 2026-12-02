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

// A canceled claim must not burn its wallet authorization without committing
// the claim. A deterministic clock cancels between signature validation and
// the final in-memory claim mutation.
func TestClaim5547InMemoryCancellationDoesNotBurnWalletProof(t *testing.T) {
	service := NewInMemoryReadService(testConfig())
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	challenge, err := service.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	req := ClaimRequest{Address: address, IdempotencyKey: "claim5547-retry", WalletChallengeID: challenge.ID, WalletSignature: "0x" + hex.EncodeToString(signature)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	service.now = func() time.Time {
		calls++
		if calls == 2 {
			cancel()
		}
		return time.Now().UTC()
	}
	if _, err := service.CreateClaim(ctx, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled claim error=%v", err)
	}
	if len(service.claimsByID) != 0 || len(service.claimIDsByIdem) != 0 {
		t.Fatalf("canceled claim created state: claims=%d keys=%d", len(service.claimsByID), len(service.claimIDsByIdem))
	}
	if stored := service.walletChallenges[challenge.ID]; stored.ConsumedAt != nil {
		t.Fatal("wallet proof consumed without an accepted claim")
	}
	service.now = func() time.Time { return time.Now().UTC() }
	created, err := service.CreateClaim(context.Background(), req)
	if err != nil || created.ID == "" {
		t.Fatalf("legitimate retry failed: %+v %v", created, err)
	}
	if stored := service.walletChallenges[challenge.ID]; stored.ConsumedAt == nil {
		t.Fatal("accepted claim did not consume wallet proof")
	}
	if _, err := service.CreateClaim(context.Background(), ClaimRequest{Address: address, WalletChallengeID: challenge.ID, WalletSignature: req.WalletSignature}); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("replay allowed: %v", err)
	}
}
