package faucet

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Direct constructors can bypass Config.Validate; the write API and Wallet
// status must still reject non-representable ERC20 metadata instead of
// approving a claim with a decimals field outside uint8 range.
func TestIter5699InvalidERC20DecimalsCannotBeClaimedOrAdvertised(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	cfg.DefaultTokenID = "erc-bad"
	cfg.Tokens = []config.TokenConfig{{ID: "erc-bad", Symbol: "BAD", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), Decimals: 256, AmountWei: big.NewInt(4)}}
	if err := cfg.Validate(); err == nil {
		t.Fatal("fixture must be invalid under Config.Validate")
	}
	for _, persistent := range []bool{false, true} {
		name := "memory"
		if persistent {
			name = "sqlite"
		}
		t.Run(name, func(t *testing.T) {
			var svc ReadService
			if persistent {
				store := openPersistentTestStore(t, "")
				defer store.Close()
				svc = newPersistentTestService(t, store, cfg, persistentTestNow())
			} else {
				svc = NewInMemoryReadService(cfg)
			}
			status, err := svc.AddressStatus(context.Background(), persistentTestAddress())
			if err != nil {
				t.Fatal(err)
			}
			if status.Eligible || status.Reason != "invalid_token" || len(status.Tokens) != 1 || status.Tokens[0].Eligible || status.Tokens[0].Reason != "invalid_token" {
				t.Fatalf("invalid ERC20 metadata advertised claimable: %+v", status)
			}
			if _, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress()}); !errors.Is(err, ErrClaimRejected) {
				t.Fatalf("invalid ERC20 metadata accepted: %v", err)
			}
		})
	}
}

// uint8's upper bound is valid for ERC20; reject only values outside the
// representable range, without accidentally disabling valid contracts.
func TestIter5700ValidERC20DecimalsBoundaryKeepsClaimsEnabled(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	cfg.DailyBudgetWei = nil
	cfg.DefaultTokenID = "erc-valid"
	cfg.Tokens = []config.TokenConfig{{ID: "erc-valid", Symbol: "VALID", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x3333333333333333333333333333333333333333"), Decimals: 255, AmountWei: big.NewInt(4)}}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("valid 255 decimals rejected by config: %v", err)
	}
	for _, persistent := range []bool{false, true} {
		name := "memory"
		if persistent {
			name = "sqlite"
		}
		t.Run(name, func(t *testing.T) {
			var svc ReadService
			if persistent {
				store := openPersistentTestStore(t, "")
				defer store.Close()
				svc = newPersistentTestService(t, store, cfg, persistentTestNow())
			} else {
				svc = NewInMemoryReadService(cfg)
			}
			status, err := svc.AddressStatus(context.Background(), persistentTestAddress())
			if err != nil || !status.Eligible || status.Reason != "eligible" {
				t.Fatalf("valid token ineligible: %v %+v", err, status)
			}
			claim, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress()})
			if err != nil || claim.TokenDecimals != 255 || claim.TokenID != "erc-valid" {
				t.Fatalf("valid token claim rejected: %v %+v", err, claim)
			}
		})
	}
}
