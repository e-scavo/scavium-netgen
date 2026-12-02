package faucet

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A generator collision must never overwrite a prior claim or hijack its
// idempotency key, even in the in-memory fallback used in development.
func TestClaim5543InMemoryDuplicateIDCannotOverwrite(t *testing.T) {
	service := NewInMemoryReadService(testConfig())
	service.SetClaimIDGenerator(func() (string, error) { return "collision-5543", nil })
	firstAddress := domain.MustValidateAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	secondAddress := domain.MustValidateAddress("0x8617E340B3D01FA5F11F306F4090FD50E238070D")
	firstRequest := ClaimRequest{Address: firstAddress, IdempotencyKey: "first-5543"}
	secondRequest := ClaimRequest{Address: secondAddress, IdempotencyKey: "second-5543"}
	first, err := service.CreateClaim(context.Background(), firstRequest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CreateClaim(context.Background(), secondRequest); err == nil {
		t.Fatal("duplicated generated claim id overwrote existing payout")
	}
	recovered, found, err := service.GetClaim(context.Background(), first.ID)
	if err != nil || !found || recovered.Address != firstAddress.Hex() {
		t.Fatalf("original payout identity lost: %+v found=%v err=%v", recovered, found, err)
	}
	repeat, err := service.CreateClaim(context.Background(), firstRequest)
	if err != nil || repeat.ID != first.ID {
		t.Fatalf("original idempotency lookup changed: %+v err=%v", repeat, err)
	}
	if _, ok := service.claimIDsByIdem[secondRequest.IdempotencyKey]; ok {
		t.Fatal("rejected claim reserved an idempotency key")
	}
	service.SetClaimIDGenerator(func() (string, error) { return "corrected-5543", nil })
	second, err := service.CreateClaim(context.Background(), secondRequest)
	if err != nil || second.ID == first.ID {
		t.Fatalf("corrected new claim rejected: %+v err=%v", second, err)
	}
	if len(service.claimsByID) != 2 {
		t.Fatalf("claim count=%d, want 2", len(service.claimsByID))
	}
}
