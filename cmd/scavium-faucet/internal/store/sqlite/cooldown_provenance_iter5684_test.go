package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// SQLite's unixepoch() accepts timestamp spellings that the authoritative
// RFC3339Nano decoder rejects. An older invalid approval must not be hidden
// by the ORDER BY/LIMIT selection of a newer valid approval.
func TestIter5684CooldownRejectsOlderSQLiteParseableNonRFC3339Evidence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	address := testClaim("cooldown-5684").Address
	for _, row := range []struct{ id, token, approved string }{
		{"older-invalid-5684", "native", "2026-11-29 09:00:00"},
		{"newer-valid-5684", "native", "2026-12-01T10:00:00Z"},
		{"other-valid-5684", "other", "2026-12-01T11:00:00Z"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, row.id, address.Hex(), row.token, row.token, "1", string(domain.ClaimStatusQueued), "2026-11-20T00:00:00Z", "2026-11-20T00:00:00Z"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300 (claim_id,campaign_id,campaign_scope,campaign_token_id,approved_at) VALUES (?,?,?,?,?)`, row.id, "", "global", row.token, row.approved); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.LastCooldownApprovalAt(ctx, address, "native"); err == nil || !strings.Contains(err.Error(), "approval") {
		t.Fatalf("older non-RFC3339 snapshot ignored: %v", err)
	}
	if _, err := s.LastCooldownApprovalAt(ctx, address, ""); err == nil {
		t.Fatal("unscoped lookup ignored corrupt evidence")
	}
	got, err := s.LastCooldownApprovalAt(ctx, address, "other")
	want := time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)
	if err != nil || !got.Equal(want) {
		t.Fatalf("other token affected by corruption: got %s err=%v", got, err)
	}
}

// A corrupt historical approval must also stop the atomic writer, not just
// the diagnostic read-side API. A rejection must leave no idempotency entry.
func TestIter5685CooldownCorruptOlderEvidenceBlocksAtomicClaim(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	base := testClaim("cooldown-corrupt-5685")
	base.TokenID = "native"
	old := now.Add(-72 * time.Hour)
	for _, row := range []struct{ id, approved string }{
		{"old-invalid-5685", strings.Replace(time.Date(old.Year(), old.Month(), old.Day(), old.Hour(), 0, 0, 0, time.UTC).Format(time.RFC3339), "T", " ", 1)},
		{"new-valid-5685", now.Add(-48 * time.Hour).Format(time.RFC3339Nano)},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, row.id, base.Address.Hex(), "native", "SCAV", "1", string(domain.ClaimStatusQueued), now.Add(-96*time.Hour).Format(time.RFC3339Nano), now.Add(-96*time.Hour).Format(time.RFC3339Nano)); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300 (claim_id,campaign_id,campaign_scope,campaign_token_id,approved_at) VALUES (?,?,?,?,?)`, row.id, "", "global", "native", row.approved); err != nil {
			t.Fatal(err)
		}
	}
	next := testClaim("new-claim-5685")
	next.Address = base.Address
	next.TokenID = "native"
	next.CreatedAt = now.Add(-time.Second)
	next.UpdatedAt = next.CreatedAt
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	_, _, _, err := s.CreateClaimWithCatalogBudgetAndCooldown(ctx, next, "attempt-5685", "native", day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, 600)
	if err == nil || !strings.Contains(err.Error(), "approval") {
		t.Fatalf("writer ignored older corrupt approval evidence: %v", err)
	}
	if _, err := s.GetClaimByIdempotencyKey(ctx, "attempt-5685"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("corrupt write reserved idempotency: %v", err)
	}
}
