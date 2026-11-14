package faucet

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestInMemoryInvalidTokenDoesNotConsumeWalletChallenge(t *testing.T) {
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
	proof := ClaimRequest{Address: address, WalletChallengeID: challenge.ID, WalletSignature: "0x" + hex.EncodeToString(signature)}
	invalid := proof
	invalid.TokenID = "missing-token"
	if _, err := service.CreateClaim(context.Background(), invalid); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("invalid token: %v", err)
	}
	valid := proof
	valid.TokenID = "native"
	if _, err := service.CreateClaim(context.Background(), valid); err != nil {
		t.Fatalf("valid claim after rejected token must retain challenge: %v", err)
	}
	if _, err := service.CreateClaim(context.Background(), valid); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("challenge replay must fail: %v", err)
	}
}
