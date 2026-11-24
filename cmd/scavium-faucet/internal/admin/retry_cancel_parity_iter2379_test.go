package admin

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter2379CancelledRetryIsNotResurrected(t *testing.T) {
	s := NewInMemoryAdminService()
	s.AddClaim(testClaim("cancelled-2379", domain.ClaimStatusQueued))
	if err := s.CancelClaim(context.Background(), "cancelled-2379", "admin"); err != nil {
		t.Fatal(err)
	}
	before, _ := s.RecentAuditLog(context.Background(), 100)
	if err := s.RetryClaim(context.Background(), "cancelled-2379", "admin"); !errors.Is(err, ErrNotRetryable) {
		t.Fatalf("cancelled retry: %v", err)
	}
	c, _, _ := s.GetClaim(context.Background(), "cancelled-2379")
	if c.Status != domain.ClaimStatusRejected || c.Reason != "cancelled by admin" {
		t.Fatalf("resurrected: %+v", c)
	}
	after, _ := s.RecentAuditLog(context.Background(), 100)
	if len(after) != len(before) {
		t.Fatal("rejected retry wrote audit")
	}
}
func TestIter2380RejectedOtherReasonCanRetry(t *testing.T) {
	s := NewInMemoryAdminService()
	c := testClaim("rejected-2380", domain.ClaimStatusRejected)
	c.Reason = "policy rejection"
	s.AddClaim(c)
	if err := s.RetryClaim(context.Background(), c.ID, "admin"); err != nil {
		t.Fatal(err)
	}
	got, _, _ := s.GetClaim(context.Background(), c.ID)
	if got.Status != domain.ClaimStatusQueued || got.Reason != "" {
		t.Fatalf("unexpected retry: %+v", got)
	}
}
func TestIter2381RetryClearsDeferredSchedule(t *testing.T) {
	s := NewInMemoryAdminService()
	c := testClaim("deferred-2381", domain.ClaimStatusFailed)
	next := time.Now().Add(time.Hour)
	c.NextAttemptAt = &next
	s.AddClaim(c)
	if err := s.RetryClaim(context.Background(), c.ID, "admin"); err != nil {
		t.Fatal(err)
	}
	got, _, _ := s.GetClaim(context.Background(), c.ID)
	if got.NextAttemptAt != nil {
		t.Fatalf("deferred retry persisted: %+v", got)
	}
}
func TestIter2382CancelledWritesHaveNoSideEffects(t *testing.T) {
	s := NewInMemoryAdminService()
	s.AddClaim(testClaim("failed-2382", domain.ClaimStatusFailed))
	s.AddClaim(testClaim("queued-2382", domain.ClaimStatusQueued))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name string
		ctx  context.Context
		call func(context.Context) error
	}{
		{"retry-cancel", ctx, func(c context.Context) error { return s.RetryClaim(c, "failed-2382", "admin") }},
		{"cancel-cancel", ctx, func(c context.Context) error { return s.CancelClaim(c, "queued-2382", "admin") }},
		{"retry-nil", nil, func(c context.Context) error { return s.RetryClaim(c, "failed-2382", "admin") }},
		{"cancel-nil", nil, func(c context.Context) error { return s.CancelClaim(c, "queued-2382", "admin") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(tc.ctx); err == nil {
				t.Fatal("invalid context accepted")
			}
		})
	}
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
	}{{"failed-2382", domain.ClaimStatusFailed}, {"queued-2382", domain.ClaimStatusQueued}} {
		c, _, _ := s.GetClaim(context.Background(), tc.id)
		if c.Status != tc.status {
			t.Fatalf("mutation: %+v", c)
		}
	}
	entries, _ := s.RecentAuditLog(context.Background(), 100)
	if len(entries) != 0 {
		t.Fatalf("unexpected audit: %+v", entries)
	}
}
