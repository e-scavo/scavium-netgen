package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestToken4529DirectCatalogRequiresLiveContextAndStore(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	token := domain.FaucetTokenCatalogEntry{ID: "ctx4529"}
	var missing *Store
	for _, store := range []*Store{nil, missing, s} {
		if _, err := store.CreateFaucetToken(nil, token); err == nil {
			t.Fatal("nil context accepted on create")
		}
		if _, err := store.UpdateFaucetToken(nil, token); err == nil {
			t.Fatal("nil context accepted on update")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.CreateFaucetToken(ctx, token); !errors.Is(err, context.Canceled) {
		t.Fatalf("create canceled: %v", err)
	}
	if _, err := s.UpdateFaucetToken(ctx, token); !errors.Is(err, context.Canceled) {
		t.Fatalf("update canceled: %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM faucet_tokens WHERE id='ctx4529'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected write: %d %v", n, err)
	}
}
