package faucet

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func TestEligibility6488_16QuarantinedAddressNeverEligible(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	ctx := context.Background()
	address := persistentTestAddress()
	now := persistentTestNow().UTC()
	claim := domain.Claim{ID: "operator-eligibility-6488-16", Address: address, TokenID: "native", AmountWei: big.NewInt(1),
		Status: domain.ClaimStatusSending, CreatedAt: now, UpdatedAt: now}
	if _, err := store.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	err := store.QuarantineUnknownSending6488_16(ctx, sqlite.OperatorSendingQuarantine6488_16{
		ClaimID: claim.ID, Recipient: address.Hex(), SenderAddress: common.HexToAddress("0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4").Hex(),
		ChainID: 1987374788, OperatorID: "test-operator", OriginalUpdatedAt: now.Format(time.RFC3339Nano),
		EvidenceSHA256: strings.Repeat("a", 64), BackupSHA256: strings.Repeat("b", 64),
	})
	if err != nil {
		t.Fatal(err)
	}
	service := newPersistentTestService(t, store, persistentTestConfig(), now)
	result, err := service.AddressStatus(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	if result.Eligible || result.Reason != "blocked" {
		t.Fatalf("quarantined recipient eligible: %+v", result)
	}
	for _, token := range result.Tokens {
		if token.Eligible || token.Reason != "blocked" {
			t.Fatalf("quarantined token eligible: %+v", token)
		}
	}
}
