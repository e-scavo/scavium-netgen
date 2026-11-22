package faucet

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// Iter1894: a durable received claim retains its creation clock until the
// recovery worker performs the real queue transition. The transition time is
// authoritative, not the service's injected clock.
func TestParity1894RecoveryPreservesDurableQueueClock(t *testing.T) {
	ctx := context.Background()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	store := openPersistentTestStore(t, "")
	defer store.Close()
	fixed := persistentTestNow().UTC().Truncate(time.Second)
	svc := NewPersistentReadServiceWithClock(cfg, store, failingQueueStore{}, store, func() time.Time { return fixed })
	svc.SetCampaignStore(store)
	svc.SetClaimIDGenerator(func() (string, error) { return "timestamp-1894", nil })
	req := ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "timestamp-1894-key"}
	if _, err := svc.CreateClaim(ctx, req); err == nil {
		t.Fatal("expected postcommit enqueue failure")
	}
	before, err := store.GetClaim(ctx, "timestamp-1894")
	if err != nil {
		t.Fatal(err)
	}
	if before.Status != domain.ClaimStatusReceived || !before.UpdatedAt.Equal(fixed) {
		t.Fatalf("unexpected received state: %+v", before)
	}
	started := time.Now().UTC().Add(-2 * time.Second)
	n, err := store.RecoverReceivedClaims(ctx, 10)
	if err != nil || n != 1 {
		t.Fatalf("recovery count=%d err=%v", n, err)
	}
	after, err := store.GetClaim(ctx, "timestamp-1894")
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != domain.ClaimStatusQueued || after.UpdatedAt.Before(started) || after.UpdatedAt.After(time.Now().UTC().Add(2*time.Second)) {
		t.Fatalf("unexpected recovered clock: %+v", after)
	}
	if !after.CreatedAt.Equal(before.CreatedAt) {
		t.Fatalf("creation timestamp changed: before=%v after=%v", before.CreatedAt, after.CreatedAt)
	}
}

// Iter1895: idempotent replay cannot replace the durable queue timestamp with
// a new caller clock, even when the caller's clock differs from the original.
func TestParity1895IdempotentReplayDoesNotRewriteQueueClock(t *testing.T) {
	ctx := context.Background()
	cfg := persistentTestConfig()
	cfg.CooldownSeconds = 0
	store := openPersistentTestStore(t, "")
	defer store.Close()
	first := newPersistentTestService(t, store, cfg, persistentTestNow())
	req := ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "timestamp-1895-key"}
	result, err := first.CreateClaim(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	original, err := store.GetClaim(ctx, result.ID)
	if err != nil {
		t.Fatal(err)
	}
	second := newPersistentTestService(t, store, cfg, persistentTestNow().Add(-time.Hour))
	replay, err := second.CreateClaim(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	current, err := store.GetClaim(ctx, result.ID)
	if err != nil {
		t.Fatal(err)
	}
	if replay.ID != result.ID || !current.UpdatedAt.Equal(original.UpdatedAt) || !current.CreatedAt.Equal(original.CreatedAt) || replay.UpdatedAt != result.UpdatedAt {
		t.Fatalf("replay changed chronology: first=%+v replay=%+v", result, replay)
	}
}
