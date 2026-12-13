package admin

import (
	"context"
	"errors"
	"math"
	"math/big"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	storesqlite "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter2359-2362: compare real persistent registration pagination with the
// in-memory implementation; context cancellation must fail closed.
func TestRegistration2359SQLiteMemoryOrderingAndCancellation(t *testing.T) {
	ctx := context.Background()
	mem := NewInMemoryAdminService()
	db, err := storesqlite.Open(filepath.Join(t.TempDir(), "registrations.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC().Truncate(time.Second)
	for i, id := range []string{"z", "a", "m", "b"} {
		reg := domain.FaucetTokenRegistration{ID: id, TokenID: "token-" + id, Symbol: "TOK", Name: "Token " + id, Type: domain.TokenTypeNative, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(10), OwnerAddress: common.HexToAddress("0x0000000000000000000000000000000000000001"), Status: domain.TokenRegistrationPending, CreatedAt: now.Add(time.Duration(i/2) * time.Second), UpdatedAt: now.Add(time.Duration(i/2) * time.Second)}
		mem.tokenRegistrations[id] = reg
		if _, err := db.CreateTokenRegistration(ctx, reg); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	ids := func(rs []domain.FaucetTokenRegistration) []string {
		out := []string{}
		for _, r := range rs {
			out = append(out, r.ID)
		}
		return out
	}
	for _, pg := range [][2]int{{1, 0}, {2, 0}, {2, 1}, {2, 3}, {0, 0}, {501, 0}, {1, -1}, {1, math.MaxInt}} {
		a, err := mem.ListTokenRegistrations(ctx, "pending", pg[0], pg[1])
		if err != nil {
			t.Fatal(err)
		}
		b, err := db.ListTokenRegistrations(ctx, domain.TokenRegistrationPending, pg[0], pg[1])
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(ids(a), ids(b)) {
			t.Fatalf("page %v: memory=%v sqlite=%v", pg, ids(a), ids(b))
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	for _, bad := range []context.Context{nil, canceled} {
		if _, err := mem.ListTokenRegistrations(bad, "", 1, 0); err == nil {
			t.Fatal("registration reader accepted invalid context")
		}
		if _, err := mem.ListOwnerCampaigns(bad, common.HexToAddress("0x1"), 1, 0); err == nil {
			t.Fatal("owner reader accepted invalid context")
		}
	}
	if _, err := mem.ListTokenRegistrations(canceled, "", 1, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}
