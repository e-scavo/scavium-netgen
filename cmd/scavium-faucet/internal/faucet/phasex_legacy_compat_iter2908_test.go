package faucet

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// TestPX14Legacy2908 verifies the Phase 30 omitted-token contract at the
// service boundary, not merely through the pure identity comparison helper.
// The idempotency key must bind to the configured default token and may not
// be reused to request a different token, even after a successful replay.
func TestPX14Legacy2908OmittedTokenReplayAndConflict(t *testing.T) {
	service := NewInMemoryReadService(testConfig())
	address := domain.MustValidateAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	ctx := context.Background()
	first, err := service.CreateClaim(ctx, ClaimRequest{Address: address, IdempotencyKey: "px14-legacy-2908"})
	if err != nil {
		t.Fatalf("legacy omitted token: %v", err)
	}
	replay, err := service.CreateClaim(ctx, ClaimRequest{Address: address, TokenID: "native", IdempotencyKey: "px14-legacy-2908"})
	if err != nil {
		t.Fatalf("explicit default replay: %v", err)
	}
	if first.ID != replay.ID {
		t.Fatalf("replay generated second claim: %s != %s", first.ID, replay.ID)
	}
	_, err = service.CreateClaim(ctx, ClaimRequest{Address: address, TokenID: "different", IdempotencyKey: "px14-legacy-2908"})
	if !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("different token replay: got %v, want ErrClaimRejected", err)
	}
	final, err := service.CreateClaim(ctx, ClaimRequest{Address: address, IdempotencyKey: "px14-legacy-2908"})
	if err != nil || final.ID != first.ID {
		t.Fatalf("conflict altered legacy replay: %v, %+v", err, final)
	}
}

// TestPX14Legacy2909 prevents a second address from hijacking a legacy
// omitted-token idempotency key, while preserving the original owner's replay.
func TestPX14Legacy2909CrossAddressReplayRejected(t *testing.T) {
	service := NewInMemoryReadService(testConfig())
	ctx := context.Background()
	owner := domain.MustValidateAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	other := domain.MustValidateAddress("0xde709f2102306220921060314715629080e2fb77")
	original, err := service.CreateClaim(ctx, ClaimRequest{Address: owner, IdempotencyKey: "px14-owner-2909"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.CreateClaim(ctx, ClaimRequest{Address: other, IdempotencyKey: "px14-owner-2909"})
	if !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("cross-address replay: got %v, want rejection", err)
	}
	replay, err := service.CreateClaim(ctx, ClaimRequest{Address: owner, IdempotencyKey: "px14-owner-2909"})
	if err != nil || replay.ID != original.ID {
		t.Fatalf("owner replay after conflict: %v, %+v", err, replay)
	}
}
