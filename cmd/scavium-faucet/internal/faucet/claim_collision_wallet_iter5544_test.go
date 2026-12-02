package faucet

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A generator collision must be detected before consuming the one-use
// signature, so a valid wallet can retry after the collision is resolved.
func TestClaim5544InMemoryCollisionPreservesSignedProof(t *testing.T) {
	service := NewInMemoryReadService(testConfig())
	service.SetClaimIDGenerator(func() (string, error) { return "claim5544-collision", nil })
	priorAddress := domain.MustValidateAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	prior, err := service.CreateClaim(context.Background(), ClaimRequest{Address: priorAddress, IdempotencyKey: "prior-5544"})
	if err != nil {
		t.Fatal(err)
	}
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
	req := ClaimRequest{Address: address, IdempotencyKey: "retry-5544", WalletChallengeID: challenge.ID, WalletSignature: "0x" + hex.EncodeToString(signature)}
	if _, err := service.CreateClaim(context.Background(), req); err == nil {
		t.Fatal("collision accepted signed claim")
	}
	if stored := service.walletChallenges[challenge.ID]; stored.ConsumedAt != nil {
		t.Fatal("collision burned wallet proof")
	}
	if got := service.claimsByID[prior.ID]; got.Address != priorAddress {
		t.Fatal("collision changed prior claim ownership")
	}
	service.SetClaimIDGenerator(func() (string, error) { return "claim5544-new", nil })
	created, err := service.CreateClaim(context.Background(), req)
	if err != nil || created.ID != "claim5544-new" {
		t.Fatalf("valid retry rejected: %+v, %v", created, err)
	}
	// Switch to a fresh generated ID: a collision would mask proof-replay
	// validation and make this assertion inconclusive.
	service.SetClaimIDGenerator(func() (string, error) { return "claim5544-replay", nil })
	if _, err := service.CreateClaim(context.Background(), ClaimRequest{Address: address, WalletChallengeID: challenge.ID, WalletSignature: req.WalletSignature}); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("replay accepted: %v", err)
	}
	if len(service.claimsByID) != 2 {
		t.Fatalf("claim count=%d", len(service.claimsByID))
	}
}
