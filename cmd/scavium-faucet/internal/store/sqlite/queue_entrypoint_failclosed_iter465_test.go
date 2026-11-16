package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter463-465: malformed queue entrypoints must never panic, reserve a claim,
// or recover a received claim, even when called with a zero batch size.
func TestQueueEntryPointsFailClosed465(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var nilStore *Store
	empty := New(nil)
	for _, tc := range []struct {
		name  string
		store *Store
		ctx   context.Context
		want  string
	}{
		{"nil-store", nilStore, context.Background(), "sqlite store"},
		{"missing-db", empty, context.Background(), "sqlite store"},
		{"nil-context", s, nil, "context"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if n, err := tc.store.RecoverReceivedClaims(tc.ctx, 1); n != 0 || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("recovery: count=%d err=%v", n, err)
			}
			if claims, err := tc.store.DequeueBatch(tc.ctx, 1); claims != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("dequeue: claims=%v err=%v", claims, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if n, err := s.RecoverReceivedClaims(ctx, 1); n != 0 || err == nil {
		t.Fatalf("cancelled recovery: %d %v", n, err)
	}
	if claims, err := s.DequeueBatch(ctx, 1); claims != nil || err == nil {
		t.Fatalf("cancelled dequeue: %v %v", claims, err)
	}
	if claims, err := s.DequeueBatch(context.Background(), 0); err != nil || len(claims) != 0 {
		t.Fatalf("zero batch: %v %v", claims, err)
	}
}

func TestQueueEntryPointsInvalidCallsPreserveClaims465(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	received := testClaim("queue-entrypoint-465-received")
	received.Status = domain.ClaimStatusReceived
	queued := testClaim("queue-entrypoint-465-queued")
	queued.Status = domain.ClaimStatusQueued
	for _, c := range []domain.Claim{received, queued} {
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.RecoverReceivedClaims(nil, 10); err == nil {
		t.Fatal("nil recovery accepted")
	}
	if _, err := s.DequeueBatch(nil, 10); err == nil {
		t.Fatal("nil dequeue accepted")
	}
	for _, c := range []domain.Claim{received, queued} {
		got, err := s.GetClaim(ctx, c.ID)
		if err != nil || got.Status != c.Status {
			t.Fatalf("claim %s changed: %+v %v", c.ID, got, err)
		}
	}
}
