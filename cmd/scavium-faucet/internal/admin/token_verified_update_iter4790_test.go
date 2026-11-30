package admin

import (
	"context"
	"errors"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestVerifiedToken4790MutableBudgetImmutableIdentity(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	req := TokenRequest{ID: "verified4790", Symbol: "VER", Name: "Verified", Type: "erc20", Address: "0x1111111111111111111111111111111111111111", OwnerAddress: "0x2222222222222222222222222222222222222222", Decimals: 18, AmountWei: "10", Enabled: true}
	if _, err := s.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.tokenRegistrations["registration4790"] = domain.FaucetTokenRegistration{TokenID: req.ID, Status: domain.TokenRegistrationApproved, Reason: "verified_owner_onchain"}
	s.mu.Unlock()
	req.AmountWei = "20"
	req.DailyBudgetWei = "100"
	req.Metadata = "updated"
	updated, err := s.UpdateToken(ctx, req.ID, req, "operator")
	if err != nil {
		t.Fatalf("verified budget/metadata update rejected: %v", err)
	}
	if updated.AmountWei.String() != "20" || updated.Metadata != "updated" {
		t.Fatalf("unexpected update: %+v", updated)
	}
	for _, mutate := range []func(*TokenRequest){func(r *TokenRequest) { r.Enabled = false }, func(r *TokenRequest) { r.OwnerAddress = "0x3333333333333333333333333333333333333333" }, func(r *TokenRequest) { r.Symbol = "NEW" }, func(r *TokenRequest) { r.Address = "0x4444444444444444444444444444444444444444" }} {
		bad := req
		mutate(&bad)
		if _, err := s.UpdateToken(ctx, req.ID, bad, "operator"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("verified identity change accepted: %v", err)
		}
	}
	tokens, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(tokens) != 1 || tokens[0].Symbol != "VER" || tokens[0].AmountWei.String() != "20" {
		t.Fatalf("state after rejected changes: %v %v", tokens, err)
	}
}

func TestVerifiedToken4791RoleAndCancellation(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	req := TokenRequest{ID: "verified4791", Symbol: "ROL", Name: "Role", Type: "erc20", Address: "0x1111111111111111111111111111111111111111", OwnerAddress: "0x2222222222222222222222222222222222222222", Decimals: 18, AmountWei: "10", Enabled: true}
	if _, err := s.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	s.tokenRegistrations["registration4791"] = domain.FaucetTokenRegistration{TokenID: req.ID, Status: domain.TokenRegistrationApproved, Reason: "verified_role_onchain"}
	s.mu.Unlock()
	req.AmountWei = "30"
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.UpdateToken(canceled, req.ID, req, "operator"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled update: %v", err)
	}
	tokens, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(tokens) != 1 || tokens[0].AmountWei.String() != "10" {
		t.Fatalf("canceled update mutated token: %v %v", tokens, err)
	}
	if _, err := s.UpdateToken(ctx, req.ID, req, "operator"); err != nil {
		t.Fatalf("verified role budget update: %v", err)
	}
	if err := s.DisableToken(ctx, req.ID, "operator"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("verified role disable: %v", err)
	}
}

func TestVerifiedToken4792ConcurrentIdentityAndBudget(t *testing.T) {
	for i := 0; i < 40; i++ {
		s := NewInMemoryAdminService()
		ctx := context.Background()
		req := TokenRequest{ID: "verified4792", Symbol: "ROL", Name: "Role", Type: "erc20", Address: "0x1111111111111111111111111111111111111111", OwnerAddress: "0x2222222222222222222222222222222222222222", Decimals: 18, AmountWei: "10", Enabled: true}
		if _, err := s.CreateToken(ctx, req, "operator"); err != nil {
			t.Fatal(err)
		}
		s.mu.Lock()
		s.tokenRegistrations["registration4792"] = domain.FaucetTokenRegistration{TokenID: req.ID, Status: domain.TokenRegistrationApproved, Reason: "verified_role_onchain"}
		s.mu.Unlock()
		budget := req
		budget.AmountWei = "20"
		bad := req
		bad.OwnerAddress = "0x3333333333333333333333333333333333333333"
		results := make(chan error, 2)
		go func() { _, err := s.UpdateToken(ctx, req.ID, budget, "operator"); results <- err }()
		go func() { _, err := s.UpdateToken(ctx, req.ID, bad, "operator"); results <- err }()
		a, b := <-results, <-results
		if !(a == nil && errors.Is(b, ErrInvalidCampaign) || b == nil && errors.Is(a, ErrInvalidCampaign)) {
			t.Fatalf("iteration %d results: %v %v", i, a, b)
		}
		tokens, err := s.ListTokens(ctx, true, 10, 0)
		if err != nil || len(tokens) != 1 || tokens[0].OwnerAddress.Hex() != req.OwnerAddress || tokens[0].AmountWei.String() != "20" {
			t.Fatalf("iteration %d state: %v %v", i, tokens, err)
		}
	}
}
