package faucet

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

// A real persistent intake must deny the same IP irrespective of the literal
// spelling supplied by a trusted proxy or by another service adapter.
func TestClaim5900PersistentBlocklistedIPAliasCannotClaim(t *testing.T) {
	ctx := context.Background()
	store := openPersistentTestStore(t, "")
	defer store.Close()
	cfg := persistentTestConfig()
	svc := newPersistentTestService(t, store, cfg, persistentTestNow())
	addr := persistentTestAddress()
	if err := store.AdminBlocklistAddWithAudit(ctx, abuse.KeyTypeIP, "2001:0DB8:0:0:0:0:0:0033", "blocked", "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, RemoteIP: "2001:db8::33"}); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("blocked IP alias admitted: %v", err)
	}
	if err := store.AdminBlocklistRemoveWithAudit(ctx, abuse.KeyTypeIP, "2001:db8::33", "operator"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateClaim(ctx, ClaimRequest{Address: addr, RemoteIP: "2001:db8::33"}); err != nil {
		t.Fatalf("unblocked IP rejected: %v", err)
	}
}
