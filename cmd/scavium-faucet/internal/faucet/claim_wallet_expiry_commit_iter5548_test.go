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

// A proof valid during verification but expired before commit cannot
// authorize a new claim, and the proof is not marked consumed on rejection.
func TestClaim5548InMemoryProofExpiresBetweenVerifyAndCommit(t *testing.T) {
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
	expires := service.walletChallenges[challenge.ID].ExpiresAt
	calls := 0
	service.now = func() time.Time {
		calls++
		if calls == 1 {
			return expires.Add(-time.Nanosecond)
		}
		return expires
	}
	_, err = service.CreateClaim(context.Background(), ClaimRequest{Address: address, IdempotencyKey: "claim5548", WalletChallengeID: challenge.ID, WalletSignature: "0x" + hex.EncodeToString(signature)})
	if !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("proof expired at commit, error=%v", err)
	}
	if len(service.claimsByID) != 0 || len(service.claimIDsByIdem) != 0 {
		t.Fatal("expired proof created claim")
	}
	if stored := service.walletChallenges[challenge.ID]; stored.ConsumedAt != nil {
		t.Fatal("expired proof marked consumed")
	}
}
