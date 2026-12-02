package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A historical CreatedAt is not the time at which an approval consumed
// cooldown. This regression uses the public budget/cooldown writer.
func TestIter5631CooldownUsesApprovalNotHistoricalCreatedAt(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	template := testClaim("cooldown-historical-5631-a")
	template.TokenID = "native"
	template.Status = domain.ClaimStatusQueued
	template.AmountWei = big.NewInt(2)
	template.CreatedAt = now.Add(-48 * time.Hour)
	template.UpdatedAt = template.CreatedAt
	first, _, reason, err := s.CreateClaimWithCatalogBudgetAndCooldown(ctx, template, "historical-5631-a", "native", dayStart, dayStart.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, 600)
	if err != nil || reason != "" || first.ID == "" {
		t.Fatalf("historical first approval: %+v reason=%s err=%v", first, reason, err)
	}
	current := template
	current.ID = "cooldown-historical-5631-b"
	current.CreatedAt = now
	current.UpdatedAt = now
	_, _, reason, err = s.CreateClaimWithCatalogBudgetAndCooldown(ctx, current, "historical-5631-b", "native", dayStart, dayStart.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, 600)
	var denied *domain.ClaimCooldownError
	if !errors.As(err, &denied) || reason != "" || denied.RetryAfterSeconds < 595 || denied.RetryAfterSeconds > 600 {
		t.Fatalf("new claim bypassed approval-time cooldown: reason=%q err=%v", reason, err)
	}
	if _, err := s.GetClaimByIdempotencyKey(ctx, "historical-5631-b"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rejected claim reserved idempotency key: %v", err)
	}
}

func TestIter5635CooldownApprovalProvenanceOffsetAndNanoseconds(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	addr := testClaim("cooldown-clock-5635").Address
	for _, row := range []struct{ id, token, approved string }{
		{"cooldown-clock-5635-1", "native", "2026-11-29T10:00:00.000000001Z"},
		{"cooldown-clock-5635-2", "native", "2026-11-29T11:00:00.000000003+01:00"},
		{"cooldown-clock-5635-3", "native", "2026-11-29T10:00:00.000000002Z"},
		{"cooldown-clock-5635-other", "other", "2026-11-29T12:00:00Z"},
	} {
		rawOld := "2026-11-20T00:00:00Z"
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at,accounting_at_3675) VALUES (?,?,?,?,?,?,?,?,?)`, row.id, addr.Hex(), row.token, row.token, "1", string(domain.ClaimStatusQueued), rawOld, rawOld, rawOld); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300 (claim_id,campaign_id,campaign_scope,campaign_token_id,approved_at) VALUES (?,?,?,?,?)`, row.id, "", "global", row.token, row.approved); err != nil {
			t.Fatal(err)
		}
	}
	latest, err := s.LastCooldownApprovalAt(ctx, addr, "native")
	want, _ := time.Parse(time.RFC3339Nano, "2026-11-29T11:00:00.000000003+01:00")
	if err != nil || !latest.Equal(want) {
		t.Fatalf("latest native approval = %v, want %v: %v", latest, want, err)
	}
	unscoped, err := s.LastCooldownApprovalAt(ctx, addr, "")
	wantOther, _ := time.Parse(time.RFC3339Nano, "2026-11-29T12:00:00Z")
	if err != nil || !unscoped.Equal(wantOther) {
		t.Fatalf("unscoped approval = %v, want %v: %v", unscoped, wantOther, err)
	}
}

func TestIter5636CooldownCorruptOlderEvidenceFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	addr := testClaim("cooldown-bad-5636").Address
	for _, row := range []struct{ id, token, approved string }{
		{"cooldown-good-5636", "native", "2026-11-29T10:00:00Z"},
		{"cooldown-bad-5636", "native", "not-a-date"},
		{"cooldown-other-5636", "other", "2026-11-29T12:00:00Z"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, row.id, addr.Hex(), row.token, row.token, "1", string(domain.ClaimStatusQueued), "2026-11-20T00:00:00Z", "2026-11-20T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300 (claim_id,campaign_id,campaign_scope,campaign_token_id,approved_at) VALUES (?,?,?,?,?)`, row.id, "", "global", row.token, row.approved); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.LastCooldownApprovalAt(ctx, addr, "native"); err == nil {
		t.Fatal("invalid authoritative approval evidence was skipped behind valid newer claim")
	}
	other, err := s.LastCooldownApprovalAt(ctx, addr, "other")
	if err != nil || other.IsZero() {
		t.Fatalf("corruption leaked across tokens: %v %v", other, err)
	}
}

func TestIter5639OversizedCooldownCannotWrapAndPermitClaim(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	huge := int(int64(^uint64(0)>>1)/int64(time.Second)) + 1
	if err := s.SetRuntimePolicy(ctx, domain.RuntimePolicy{CooldownSeconds: huge}); err == nil {
		t.Fatal("unsafe runtime cooldown policy accepted")
	}
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	a := testClaim("cooldown-huge-5639-a")
	a.TokenID = "native"
	a.Status = domain.ClaimStatusQueued
	a.CreatedAt = now.Add(-time.Second)
	a.UpdatedAt = a.CreatedAt
	if _, _, reason, err := s.CreateClaimWithCatalogBudgetAndCooldown(ctx, a, "huge-5639-a", "native", start, start.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, 0); err != nil || reason != "" {
		t.Fatalf("seed: %q %v", reason, err)
	}
	b := a
	b.ID = "cooldown-huge-5639-b"
	_, _, reason, err := s.CreateClaimWithCatalogBudgetAndCooldown(ctx, b, "huge-5639-b", "native", start, start.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, huge)
	if err == nil {
		t.Fatalf("oversized cooldown wrapped and did not fail closed: reason=%q", reason)
	}
	if _, err := s.GetClaimByIdempotencyKey(ctx, "huge-5639-b"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unsafe claim persisted: %v", err)
	}
}
