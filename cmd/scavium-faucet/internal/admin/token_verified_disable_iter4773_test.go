package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestToken4773VerifiedRegistrationCannotDisableInMemory(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	token := TokenRequest{ID: "verified-4773", Symbol: "NAT", Name: "Native", Type: "native", AmountWei: "100", Enabled: true}
	if _, err := s.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.tokenRegistrations["registration-4773"] = domain.FaucetTokenRegistration{ID: "registration-4773", TokenID: token.ID, Status: domain.TokenRegistrationApproved, Reason: "verified_owner_onchain", OwnerAddress: common.HexToAddress("0x0000000000000000000000000000000000000001")}
	s.mu.Unlock()
	if err := s.DisableToken(ctx, token.ID, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("verified disable: %v", err)
	}
	rows, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(rows) != 1 || !rows[0].Enabled {
		t.Fatalf("token mutated: %+v %v", rows, err)
	}
}

func TestToken4774UnverifiedRegistrationCanDisableInMemory(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	token := TokenRequest{ID: "unverified-4774", Symbol: "NAT", Name: "Native", Type: "native", AmountWei: "100", Enabled: true}
	if _, err := s.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.tokenRegistrations["registration-4774"] = domain.FaucetTokenRegistration{ID: "registration-4774", TokenID: token.ID, Status: domain.TokenRegistrationApproved, Reason: "manual_review"}
	s.mu.Unlock()
	if err := s.DisableToken(ctx, token.ID, "actor"); err != nil {
		t.Fatalf("manual registration disable: %v", err)
	}
	rows, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].Enabled {
		t.Fatalf("token state: %+v %v", rows, err)
	}
}

func TestToken4775VerifiedDisableViaFacade(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	ctx := context.Background()
	token := TokenRequest{ID: "verified-4775", Symbol: "NAT", Name: "Native", Type: "native", AmountWei: "100", Enabled: true}
	if _, err := s.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	s.fallback.mu.Lock()
	s.fallback.tokenRegistrations["registration-4775"] = domain.FaucetTokenRegistration{ID: "registration-4775", TokenID: token.ID, Status: domain.TokenRegistrationApproved, Reason: "verified_role_onchain"}
	s.fallback.mu.Unlock()
	if err := s.DisableToken(ctx, token.ID, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("facade verified disable: %v", err)
	}
	rows, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(rows) != 1 || !rows[0].Enabled {
		t.Fatalf("facade token mutated: %+v %v", rows, err)
	}
}

func TestToken4776CanceledDisablePreservesState(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	token := TokenRequest{ID: "canceled-4776", Symbol: "NAT", Name: "Native", Type: "native", AmountWei: "100", Enabled: true}
	if _, err := s.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.DisableToken(canceled, token.ID, "actor"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	rows, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(rows) != 1 || !rows[0].Enabled {
		t.Fatalf("cancel mutated token: %+v %v", rows, err)
	}
}
