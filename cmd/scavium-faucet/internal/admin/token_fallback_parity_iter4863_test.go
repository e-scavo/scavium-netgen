package admin

import (
	"context"
	"errors"
	"testing"
	"time"
)

func fallbackToken4863() TokenRequest {
	return TokenRequest{ID: "fallback4863", Symbol: "FBK", Name: "Fallback", Type: "erc20", Address: "0x1111111111111111111111111111111111111111", OwnerAddress: "0x2222222222222222222222222222222222222222", Decimals: 18, AmountWei: "10", Enabled: true}
}

// Iter4863: ordinary metadata updates must never bypass a revocation in fallback mode.
func TestFallback4863RevocationCannotBeBypassed(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	req := fallbackToken4863()
	if _, err := s.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableToken(ctx, req.ID, "operator"); err != nil {
		t.Fatal(err)
	}
	before := s.dynamicTokens[req.ID]
	req.Metadata = "attempted-reactivation"
	if _, err := s.UpdateToken(ctx, req.ID, req, "operator"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("reactivation error=%v", err)
	}
	after := s.dynamicTokens[req.ID]
	if after.Enabled || after.Metadata != before.Metadata || !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("rejected update mutated token: %+v", after)
	}
	req.Enabled = false
	req.Metadata = "legitimate metadata"
	updated, err := s.UpdateToken(ctx, req.ID, req, "operator")
	if err != nil || updated.Enabled || updated.Metadata != "legitimate metadata" {
		t.Fatalf("disabled metadata update=%+v err=%v", updated, err)
	}
}

// Iter4864/4865: clock rollback cannot make fallback metadata/disable writes regress.
func TestFallback4864VersionMonotonicAcrossMutations(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	req := fallbackToken4863()
	base := time.Date(2032, 1, 1, 0, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return base }
	created, err := s.CreateToken(ctx, req, "operator")
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return base.Add(-time.Hour) }
	req.Metadata = "new"
	updated, err := s.UpdateToken(ctx, req.ID, req, "operator")
	if err != nil || !updated.UpdatedAt.After(created.UpdatedAt) {
		t.Fatalf("update version: %v %v %v", err, created.UpdatedAt, updated.UpdatedAt)
	}
	if err := s.DisableToken(ctx, req.ID, "operator"); err != nil {
		t.Fatal(err)
	}
	disabled := s.dynamicTokens[req.ID]
	if !disabled.UpdatedAt.After(updated.UpdatedAt) {
		t.Fatalf("disable regressed: %v <= %v", disabled.UpdatedAt, updated.UpdatedAt)
	}
	// Iter5113: token revocation is a one-way transition. A second ordinary
	// disable is not a new mutation: it must return ErrNotFound, preserve the
	// version, and avoid publishing another audit event (SQLite parity).
	beforeAudit, err := s.RecentAuditLog(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DisableToken(ctx, req.ID, "operator"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("repeated disable must be rejected: %v", err)
	}
	if !s.dynamicTokens[req.ID].UpdatedAt.Equal(disabled.UpdatedAt) {
		t.Fatal("rejected repeated disable changed version")
	}
	afterAudit, err := s.RecentAuditLog(ctx, 100)
	if err != nil || len(afterAudit) != len(beforeAudit) {
		t.Fatalf("rejected repeated disable changed audit: %d -> %d, err=%v", len(beforeAudit), len(afterAudit), err)
	}
}

// Iter4866: rejected authority bypass must not publish audit evidence; an
// authorized metadata change of a disabled token still publishes exactly one.
func TestFallback4866RejectedReactivationAuditIsolation(t *testing.T) {
	s := NewInMemoryAdminService()
	ctx := context.Background()
	req := fallbackToken4863()
	if _, err := s.CreateToken(ctx, req, "operator"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableToken(ctx, req.ID, "operator"); err != nil {
		t.Fatal(err)
	}
	before, err := s.RecentAuditLog(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	req.Metadata = "unauthorized"
	if _, err := s.UpdateToken(ctx, req.ID, req, "operator"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("unexpected error: %v", err)
	}
	after, err := s.RecentAuditLog(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Fatalf("rejected update appended audit: %d -> %d", len(before), len(after))
	}
	req.Enabled = false
	if _, err := s.UpdateToken(ctx, req.ID, req, "operator"); err != nil {
		t.Fatal(err)
	}
	after, err = s.RecentAuditLog(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before)+1 {
		t.Fatalf("valid update missing audit: %d -> %d", len(before), len(after))
	}
}
