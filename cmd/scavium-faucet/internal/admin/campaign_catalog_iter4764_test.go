package admin

import (
	"context"
	"errors"
	"sync"
	"testing"
)

// Iter4764: active campaigns cannot reference an unregistered custom token.
func TestCampaign4764UnknownCustomTokenCannotActivate(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	r := CampaignRequest{ID: "iter4764", Name: "custom", TokenID: "unregistered-4764", Scope: "public", Enabled: true}
	if _, err := s.CreateCampaign(ctx, r, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("unknown token activation: %v", err)
	}
	r.Enabled = false
	if _, err := s.CreateCampaign(ctx, r, "actor"); err != nil {
		t.Fatalf("disabled draft: %v", err)
	}
	r.Enabled = true
	if _, err := s.UpdateCampaign(ctx, r.ID, r, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("unknown token reactivation: %v", err)
	}
	rows, err := s.ListCampaigns(ctx, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].Enabled {
		t.Fatalf("state after rejection: %+v %v", rows, err)
	}
}

// Iter4765: built-in native remains usable; a catalog native token must be registered and enabled.
func TestCampaign4765RegisteredNativeActivation(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	r := CampaignRequest{ID: "iter4765", Name: "native", TokenID: "native", Scope: "public", Enabled: true}
	if _, err := s.CreateCampaign(ctx, r, "actor"); err != nil {
		t.Fatalf("built-in native: %v", err)
	}
	token := TokenRequest{ID: "catalog-native-4765", Symbol: "NAT", Name: "Native", Type: "native", AmountWei: "100", Enabled: false}
	if _, err := s.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	r.ID = "iter4765-catalog"
	r.TokenID = token.ID
	if _, err := s.CreateCampaign(ctx, r, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("disabled token: %v", err)
	}
	// Iter4969: generic UpdateToken must not reactivate a disabled token;
	// activation requires verified authority. Test the enabled catalog path
	// with a separately registered enabled token instead.
	token.Enabled = true
	if _, err := s.UpdateToken(ctx, token.ID, token, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("unverified reactivation: %v", err)
	}
	token.ID = "catalog-native-enabled-4765"
	if _, err := s.CreateToken(ctx, token, "actor"); err != nil {
		t.Fatal(err)
	}
	r.TokenID = token.ID
	if _, err := s.CreateCampaign(ctx, r, "actor"); err != nil {
		t.Fatalf("enabled registered native: %v", err)
	}
}

// Iter4766: SQLite facade with no durable campaign adapter must enforce the same activation guard.
func TestCampaign4766FacadeUnknownTokenCannotActivate(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	ctx := context.Background()
	r := CampaignRequest{ID: "iter4766", Name: "custom", TokenID: "unregistered-4766", Scope: "public", Enabled: true}
	if _, err := s.CreateCampaign(ctx, r, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("facade activation: %v", err)
	}
	r.Enabled = false
	if _, err := s.CreateCampaign(ctx, r, "actor"); err != nil {
		t.Fatalf("facade draft: %v", err)
	}
	r.Enabled = true
	if _, err := s.UpdateCampaign(ctx, r.ID, r, "actor"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("facade reactivation: %v", err)
	}
}

// Iter4767: concurrent draft activation and token registration cannot leave an active orphan campaign.
func TestCampaign4767ConcurrentCatalogRegistrationAndActivation(t *testing.T) {
	for i := 0; i < 40; i++ {
		s := NewInMemoryAdminService()
		ctx := context.Background()
		r := CampaignRequest{ID: "iter4767", Name: "custom", TokenID: "catalog-4767", Scope: "public", Enabled: false}
		if _, err := s.CreateCampaign(ctx, r, "actor"); err != nil {
			t.Fatal(err)
		}
		r.Enabled = true
		token := TokenRequest{ID: r.TokenID, Symbol: "NAT", Name: "Native", Type: "native", AmountWei: "100", Enabled: true}
		var wg sync.WaitGroup
		wg.Add(2)
		var updateErr, createErr error
		go func() { defer wg.Done(); _, updateErr = s.UpdateCampaign(ctx, r.ID, r, "actor") }()
		go func() { defer wg.Done(); _, createErr = s.CreateToken(ctx, token, "actor") }()
		wg.Wait()
		if createErr != nil {
			t.Fatalf("registration %d: %v", i, createErr)
		}
		if updateErr != nil && !errors.Is(updateErr, ErrInvalidCampaign) {
			t.Fatalf("activation %d: %v", i, updateErr)
		}
		rows, err := s.ListCampaigns(ctx, 10, 0)
		if err != nil || len(rows) != 1 {
			t.Fatalf("list %d: %+v %v", i, rows, err)
		}
		if rows[0].Enabled {
			tokens, err := s.ListTokens(ctx, true, 10, 0)
			if err != nil || len(tokens) != 1 || !tokens[0].Enabled {
				t.Fatalf("orphan %d: %+v %v", i, tokens, err)
			}
		}
	}
}
