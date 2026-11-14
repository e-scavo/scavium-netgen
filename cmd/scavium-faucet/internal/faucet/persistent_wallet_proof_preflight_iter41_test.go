package faucet

import (
	"context"
	"errors"
	"testing"
)

// A rejected claim must not attempt to consume a wallet challenge before
// validating the requested token. The missing challenge acts as a sentinel:
// the expected error is the token error, not invalid_wallet_challenge.
func TestPersistentClaimInvalidTokenPrecedesWalletProofIter41(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	service := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	_, err := service.CreateClaim(context.Background(), ClaimRequest{
		Address:           persistentTestAddress(),
		TokenID:           "nonexistent-token-iter41",
		WalletChallengeID: "missing-challenge-iter41",
		WalletSignature:   "0xdeadbeef",
	})
	if err == nil {
		t.Fatal("expected invalid token")
	}
	if errors.Is(err, ErrWalletChallengeInvalid) {
		t.Fatalf("wallet challenge checked before invalid token: %v", err)
	}
	var ce *ClaimError
	if !errors.As(err, &ce) || ce.Reason == "invalid_wallet_challenge" {
		t.Fatalf("expected token rejection before wallet proof, got %v", err)
	}
}
