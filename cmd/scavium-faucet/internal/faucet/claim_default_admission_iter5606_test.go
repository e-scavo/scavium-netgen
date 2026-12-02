package faucet

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A stale explicit default is never an instruction to pay the first asset.
func TestIter5606ExplicitMissingDefaultNeverPaysFirstAsset(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.DefaultTokenID = "missing"
	cfg.CooldownSeconds = 0
	cfg.Tokens = []config.TokenConfig{{ID: "first", Symbol: "FIRST", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(3)}}
	for _, persistent := range []bool{false, true} {
		name := "memory"
		if persistent {
			name = "sqlite"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			var svc ReadService
			if persistent {
				db := openPersistentTestStore(t, "")
				defer db.Close()
				svc = newPersistentTestService(t, db, cfg, persistentTestNow())
			} else {
				svc = NewInMemoryReadService(cfg)
			}
			status, err := svc.AddressStatus(ctx, persistentTestAddress())
			if err != nil {
				t.Fatal(err)
			}
			if status.Eligible || status.Reason != "invalid_token" {
				t.Fatalf("invalid default advertised payable: %+v", status)
			}
			_, err = svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress()})
			if !errors.Is(err, ErrClaimRejected) {
				t.Fatalf("invalid explicit default silently paid first asset: %v", err)
			}
			claim, err := svc.CreateClaim(ctx, ClaimRequest{Address: persistentTestAddress(), TokenID: "first"})
			if err != nil || claim.TokenID != "first" {
				t.Fatalf("explicit valid asset must still work: claim=%+v err=%v", claim, err)
			}
		})
	}
}

// With no explicit default, the historical first-token behavior is retained
// when a catalog has no token named native; eligibility must reflect it.
func TestIter5607LegacyEmptyDefaultWithoutNativeMatchesWriter(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.DefaultTokenID = ""
	cfg.CooldownSeconds = 0
	cfg.Tokens = []config.TokenConfig{{ID: "first", Symbol: "FIRST", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(3)}}
	for _, persistent := range []bool{false, true} {
		name := "memory"
		if persistent {
			name = "sqlite"
		}
		t.Run(name, func(t *testing.T) {
			var svc ReadService
			if persistent {
				db := openPersistentTestStore(t, "")
				defer db.Close()
				svc = newPersistentTestService(t, db, cfg, persistentTestNow())
			} else {
				svc = NewInMemoryReadService(cfg)
			}
			status, err := svc.AddressStatus(context.Background(), persistentTestAddress())
			if err != nil {
				t.Fatal(err)
			}
			if !status.Eligible || status.Reason != "eligible" {
				t.Fatalf("legacy first token not reflected in status: %+v", status)
			}
			created, err := svc.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress()})
			if err != nil || created.TokenID != "first" {
				t.Fatalf("legacy first token writer: %+v %v", created, err)
			}
		})
	}
}

func TestIter5608ZeroAddressNotAdvertisedEligible(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	for _, persistent := range []bool{false, true} {
		name := "memory"
		if persistent {
			name = "sqlite"
		}
		t.Run(name, func(t *testing.T) {
			var svc ReadService
			if persistent {
				db := openPersistentTestStore(t, "")
				defer db.Close()
				svc = newPersistentTestService(t, db, cfg, persistentTestNow())
			} else {
				svc = NewInMemoryReadService(cfg)
			}
			status, err := svc.AddressStatus(context.Background(), [20]byte{})
			if err != nil {
				t.Fatal(err)
			}
			if status.Eligible || status.Reason != "invalid_address" {
				t.Fatalf("unspendable recipient eligible: %+v", status)
			}
			for _, token := range status.Tokens {
				if token.Eligible || token.Reason != "invalid_address" {
					t.Fatalf("token eligible for zero recipient: %+v", token)
				}
			}
		})
	}
}
