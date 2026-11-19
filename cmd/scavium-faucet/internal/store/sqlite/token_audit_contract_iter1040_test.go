package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestTokenAuditBoundariesIter1040(t *testing.T) {
	var nilStore *Store
	token := domain.FaucetTokenCatalogEntry{ID: "audit-1040"}
	for _, tc := range []struct {
		name  string
		store *Store
		ctx   context.Context
		actor string
	}{
		{"nil store create", nilStore, context.Background(), "operator"},
		{"nil context create", nil, nil, "operator"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.store
			if tc.name == "nil context create" {
				s = openTempStore(t)
				defer s.Close()
			}
			if _, err := s.CreateFaucetTokenWithAudit(tc.ctx, token, tc.actor); err == nil {
				t.Fatal("create must fail closed")
			}
			if _, err := s.UpdateFaucetTokenWithAudit(tc.ctx, token, tc.actor); err == nil {
				t.Fatal("update must fail closed")
			}
		})
	}
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, actor := range []string{"", "  "} {
		if _, err := s.CreateFaucetTokenWithAudit(ctx, token, actor); err == nil {
			t.Fatal("create accepted anonymous actor")
		}
		if _, err := s.UpdateFaucetTokenWithAudit(ctx, token, actor); err == nil {
			t.Fatal("update accepted anonymous actor")
		}
	}
	if _, err := s.GetFaucetToken(ctx, token.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("anonymous mutation wrote token: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.CreateFaucetTokenWithAudit(cancelled, token, "operator"); !errors.Is(err, context.Canceled) {
		t.Fatalf("create cancelled: %v", err)
	}
	if _, err := s.UpdateFaucetTokenWithAudit(cancelled, token, "operator"); !errors.Is(err, context.Canceled) {
		t.Fatalf("update cancelled: %v", err)
	}
}
