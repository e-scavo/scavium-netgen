package admin

import (
	"context"
	"errors"
	"math"
	"math/big"
	"path/filepath"
	"reflect"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter2353-2355: compare observable catalog IDs and page boundaries between
// the in-memory operator implementation and the persistent SQLite backend.
// This exercises the real public readers, not two copies of one algorithm.
func TestCatalog2353BackendParityPagesAndCancellation(t *testing.T) {
	ctx := context.Background()
	mem := NewInMemoryAdminService()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "catalog-parity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for i, id := range []string{"zeta", "alpha", "middle", "beta", "omega"} {
		enabled := i%2 == 0
		entry := domain.FaucetTokenCatalogEntry{ID: id, Symbol: "TOK", Name: id, Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), Enabled: enabled, Source: "admin"}
		mem.dynamicTokens[id] = entry
		if _, err := db.CreateFaucetToken(ctx, entry); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	// Iter2353: ordering, filtering, default limits and page boundaries.
	// Iter2355: extreme offsets must not overflow or wrap into valid pages.
	for _, enabled := range []bool{false, true} {
		for _, page := range [][2]int{{1, 0}, {2, 0}, {2, 1}, {2, 3}, {2, 5}, {0, 0}, {-1, 0}, {501, 0}, {1, -1}, {1, math.MaxInt}} {
			limit, offset := page[0], page[1]
			want, err := mem.ListTokens(ctx, enabled, limit, offset)
			if err != nil {
				t.Fatal(err)
			}
			got, err := db.ListFaucetTokens(ctx, enabled, limit, offset)
			if err != nil {
				t.Fatalf("sqlite enabled=%v limit=%d offset=%d: %v", enabled, limit, offset, err)
			}
			ids := func(entries []domain.FaucetTokenCatalogEntry) []string {
				out := []string{}
				for _, e := range entries {
					out = append(out, e.ID)
				}
				return out
			}
			if !reflect.DeepEqual(ids(want), ids(got)) {
				t.Fatalf("enabled=%v limit=%d offset=%d: memory=%v sqlite=%v", enabled, limit, offset, ids(want), ids(got))
			}
		}
	}
	// Iter2354: a canceled request is rejected by both implementations, even
	// if the in-memory backend could otherwise finish synchronously.
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := mem.ListTokens(canceled, true, 1, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("memory canceled: %v", err)
	}
	if _, err := db.ListFaucetTokens(canceled, true, 1, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("sqlite canceled: %v", err)
	}
	if _, err := mem.ListTokens(nil, true, 1, 0); err == nil {
		t.Fatal("memory nil context accepted")
	}
}
