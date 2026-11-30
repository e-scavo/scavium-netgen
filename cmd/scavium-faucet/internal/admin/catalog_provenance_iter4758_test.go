package admin

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestCatalog4758FallbackPreservesRegistrationProvenance(t *testing.T) {
	ctx := context.Background()
	s := NewInMemoryAdminService()
	req := TokenRequest{ID: "provenance-4758", Symbol: "PRV", Name: "Original", Type: string(domain.TokenTypeNative), AmountWei: "100", Enabled: true}
	if _, err := s.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	token := s.dynamicTokens[req.ID]
	token.Source = "wallet_registration"
	s.dynamicTokens[req.ID] = token
	s.mu.Unlock()
	req.Name = "Metadata changed"
	updated, err := s.UpdateToken(ctx, req.ID, req, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Source != "wallet_registration" || updated.Name != req.Name {
		t.Fatalf("provenance changed: %+v", updated)
	}
	rows, err := s.ListTokens(ctx, true, 10, 0)
	if err != nil || len(rows) != 1 || rows[0].Source != "wallet_registration" {
		t.Fatalf("persisted provenance changed: %+v %v", rows, err)
	}
}

func TestCatalog4759SQLiteFallbackPreservesProvenance(t *testing.T) {
	ctx := context.Background()
	fallback := NewInMemoryAdminService()
	req := TokenRequest{ID: "provenance-4759", Symbol: "PRV", Name: "Original", Type: string(domain.TokenTypeNative), AmountWei: "100", Enabled: true}
	if _, err := fallback.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatal(err)
	}
	fallback.mu.Lock()
	token := fallback.dynamicTokens[req.ID]
	token.Source = "wallet_registration"
	fallback.dynamicTokens[req.ID] = token
	fallback.mu.Unlock()
	svc := &SQLiteReadAdminService{fallback: fallback}
	req.Name = "Changed via facade"
	updated, err := svc.UpdateToken(ctx, req.ID, req, "operator")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Source != "wallet_registration" {
		t.Fatalf("facade lost source: %+v", updated)
	}
}
