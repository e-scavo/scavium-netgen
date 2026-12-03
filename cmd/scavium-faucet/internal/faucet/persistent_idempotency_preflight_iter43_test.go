package faucet

import (
	"context"
	"strings"

	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// The unsupported writer must fail before token, Wallet proof or claim writes.
func TestPersistentClaimIdempotencyPreflightIter43(t *testing.T) {
	store := &noIdempotencyClaimStoreIter42{}
	service := &PersistentReadService{claims: store}
	_, err := service.CreateClaim(context.Background(), ClaimRequest{
		Address:           common.HexToAddress("0x1111111111111111111111111111111111111111"),
		IdempotencyKey:    " retry-key ",
		WalletChallengeID: "missing-challenge",
		WalletSignature:   "0xdeadbeef",
	})
	if err == nil || !strings.Contains(err.Error(), "atomic claim idempotency unavailable") {
		t.Fatalf("expected capability rejection before wallet proof, got %v", err)
	}
	if store.writes != 0 {
		t.Fatalf("unexpected claim writes: %d", store.writes)
	}
}
