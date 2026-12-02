package faucet

import (
	"context"
	"testing"
)

func TestIter5603OmittedDefaultTokenIDResolvesLegacyNativeStatus(t *testing.T) {
	cfg := persistentTestConfig()
	cfg.DefaultTokenID = ""
	cfg.CooldownSeconds = 0
	ctx := context.Background()
	addr := persistentTestAddress()
	memory := NewInMemoryReadService(cfg)
	m, err := memory.AddressStatus(ctx, addr)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Eligible || m.Reason != "eligible" || len(m.Tokens) != 1 || m.Tokens[0].TokenID != "native" {
		t.Fatalf("omitted default ID should match native writer: %+v", m)
	}
	if _, err = memory.CreateClaim(ctx, ClaimRequest{Address: addr}); err != nil {
		t.Fatalf("legacy memory writer: %v", err)
	}
	store := openPersistentTestStore(t, "")
	defer store.Close()
	durable := newPersistentTestService(t, store, cfg, persistentTestNow())
	d, err := durable.AddressStatus(ctx, addr)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Eligible || d.Reason != "eligible" || len(d.Tokens) != 1 || d.Tokens[0].TokenID != "native" {
		t.Fatalf("omitted default ID should match durable native writer: %+v", d)
	}
	if _, err = durable.CreateClaim(ctx, ClaimRequest{Address: addr}); err != nil {
		t.Fatalf("legacy SQLite writer: %v", err)
	}
}
