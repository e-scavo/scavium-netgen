package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The immutable approval snapshot is authoritative over both the compatibility
// accounting column and the caller-controlled creation timestamp.
func TestAccounting3741ApprovalSnapshotPrecedence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	day := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	old := formatTime(day.Add(-24 * time.Hour))
	current := formatTime(day.Add(time.Hour))
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at,accounting_at_3675) VALUES (?,?,?,?,?,?,?,?,?)`, "snapshot-3741", "0x1111111111111111111111111111111111111111", "SCV", "SCV", "7", string(domain.ClaimStatusReceived), old, old, old); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300 (claim_id,campaign_id,campaign_scope,campaign_token_id,approved_at) VALUES (?,?,?,?,?)`, "snapshot-3741", "", "global", "SCV", current); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		start time.Time
		want  int64
	}{{"approval", day, 7}, {"old", day.Add(-24 * time.Hour), 0}} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", tc.start, tc.start.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
			if err != nil || got.Cmp(big.NewInt(tc.want)) != 0 {
				t.Fatalf("usage=%v want=%d err=%v", got, tc.want, err)
			}
		})
	}
}

// Corrupt authoritative provenance must never be replaced with a valid legacy
// timestamp: that would silently move budget consumption to a different day.
func TestAccounting3742CorruptApprovalSnapshotFailsClosed(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	day := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	at := formatTime(day.Add(time.Hour))
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at,accounting_at_3675) VALUES (?,?,?,?,?,?,?,?,?)`, "snapshot-3742", "0x1111111111111111111111111111111111111111", "SCV", "SCV", "7", string(domain.ClaimStatusReceived), at, at, at); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300 (claim_id,campaign_id,campaign_scope,campaign_token_id,approved_at) VALUES (?,?,?,?,?)`, "snapshot-3742", "", "global", "SCV", "not-a-date"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", day, day.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived}); err == nil {
		t.Fatal("corrupt approval evidence must fail closed")
	}
}

// Invalid authoritative evidence must be scoped to the requested token, while
// the unscoped budget reader must detect it.
func TestAccounting3743SnapshotCorruptionIsolatedByToken(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	day := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	at := formatTime(day.Add(time.Hour))
	for _, tc := range []struct{ id, token, approved string }{{"good-3743", "SCV", at}, {"bad-3743", "OTHER", "bad-time"}} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at,accounting_at_3675) VALUES (?,?,?,?,?,?,?,?,?)`, tc.id, "0x1111111111111111111111111111111111111111", tc.token, tc.token, "3", string(domain.ClaimStatusReceived), at, at, at); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO claim_approval_policy_snapshots_3300 (claim_id,campaign_id,campaign_scope,campaign_token_id,approved_at) VALUES (?,?,?,?,?)`, tc.id, "", "global", tc.token, tc.approved); err != nil {
			t.Fatal(err)
		}
	}
	statuses := []domain.ClaimStatus{domain.ClaimStatusReceived}
	got, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", day, day.Add(24*time.Hour), statuses)
	if err != nil || got.Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("valid scoped usage=%v err=%v", got, err)
	}
	if _, err := s.DailyClaimAmountWei(ctx, day, day.Add(24*time.Hour), statuses); err == nil {
		t.Fatal("unscoped usage must reject corrupt provenance")
	}
}
