package sqlite

import (
	"context"
	"testing"
	"time"
)

// TestRecovery911FenceABARejectsStaleTokens checks that the generation is
// durable across independent handles and that a former owner cannot release
// or renew a successor's lease, even when the same owner name is reused.
func TestRecovery911FenceABARejectsStaleTokens(t *testing.T) {
	ctx := context.Background()
	seed, claim := setupSendingRPC235(t)
	var path string
	if err := seed.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := seed.Close(); err != nil {
		t.Fatal(err)
	}
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	third, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	old, err := first.AcquireReconciliationFence(ctx, "same-owner-911", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.ReleaseReconciliationFence(ctx, *old); err != nil {
		t.Fatal(err)
	}
	current, err := second.AcquireReconciliationFence(ctx, "same-owner-911", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if current.Generation <= old.Generation {
		t.Fatalf("nonmonotonic generations: old=%d new=%d", old.Generation, current.Generation)
	}
	if err := first.ReleaseReconciliationFence(ctx, *old); err == nil {
		t.Fatal("stale token released successor")
	}
	if _, err := first.RenewReconciliationFence(ctx, *old, time.Minute); err == nil {
		t.Fatal("stale token renewed successor")
	}
	if _, err := third.AcquireReconciliationFence(ctx, "other-owner-911", time.Minute); err == nil {
		t.Fatal("successor fence was stolen")
	}
	assertPendingWithoutProof320(t, third, claim)
	if err := second.ReleaseReconciliationFence(ctx, *current); err != nil {
		t.Fatal(err)
	}
	next, err := third.AcquireReconciliationFence(ctx, "other-owner-911", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if next.Generation <= current.Generation {
		t.Fatal("generation did not increase after handoff")
	}
	if err := third.ReleaseReconciliationFence(ctx, *next); err != nil {
		t.Fatal(err)
	}
	assertPendingWithoutProof320(t, third, claim)
}

// TestRecovery911InvalidOwnersNeverMutateFence tests malformed lease inputs
// against the same persisted journal without introducing timing dependencies.
func TestRecovery911InvalidOwnersNeverMutateFence(t *testing.T) {
	ctx := context.Background()
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	for _, owner := range []string{"", " owner", "owner ", "owner\nline", "owner\x00suffix", string(make([]byte, 257))} {
		if _, err := s.AcquireReconciliationFence(ctx, owner, time.Second); err == nil {
			t.Fatalf("accepted invalid owner %q", owner)
		}
		assertPendingWithoutProof320(t, s, claim)
	}
	for _, ttl := range []time.Duration{0, -time.Second, time.Hour + time.Nanosecond} {
		if _, err := s.AcquireReconciliationFence(ctx, "valid-owner-911", ttl); err == nil {
			t.Fatalf("accepted invalid ttl %v", ttl)
		}
	}
	token, err := s.AcquireReconciliationFence(ctx, "valid-owner-911", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseReconciliationFence(ctx, *token); err != nil {
		t.Fatal(err)
	}
	assertPendingWithoutProof320(t, s, claim)
}
