package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestApproval3351RejectsCorruptCampaignEligibilityWindow(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "campaign-window.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("campaign-window-3351")
	c.CreatedAt = now
	c.UpdatedAt = now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	original, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || !original.PolicyProvenanceAvailable {
		t.Fatalf("original: %+v %v", original, err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='claim_approval_policy_snapshots_3300' AND sql LIKE '%UPDATE%'`)
	if err != nil {
		t.Fatal(err)
	}
	var triggers []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		triggers = append(triggers, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	for _, name := range triggers {
		if _, err := s.db.ExecContext(ctx, `DROP TRIGGER "`+name+`"`); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ start, end any }{
		{"bad", nil}, {nil, "bad"},
		{"2026-01-01T00:00:00+00:00", nil},
		{"2026-01-02T00:00:00Z", "2026-01-01T00:00:00Z"},
		{"2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"},
	} {
		if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET campaign_starts_at_3304=?,campaign_ends_at_3304=? WHERE claim_id=?`, tc.start, tc.end, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted corrupt campaign window: %#v", tc)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET campaign_starts_at_3304=NULL,campaign_ends_at_3304=NULL WHERE claim_id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatalf("restored: %v", err)
	}
}

// Iter3352: valid, independently captured campaign bounds survive a physical
// SQLite restart. They are read from the immutable snapshot, not campaigns.
func TestApproval3352CampaignWindowPersistsAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "campaign-restart.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := testClaim("campaign-window-3352")
	c.CreatedAt = now
	c.UpdatedAt = now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='claim_approval_policy_snapshots_3300' AND sql LIKE '%UPDATE%'`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	for _, name := range names {
		if _, err := s.db.ExecContext(ctx, `DROP TRIGGER "`+name+`"`); err != nil {
			t.Fatal(err)
		}
	}
	start, end := "2026-01-01T00:00:00Z", "2026-12-31T23:59:59Z"
	if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET campaign_starts_at_3304=?,campaign_ends_at_3304=? WHERE claim_id=?`, start, end, c.ID); err != nil {
		t.Fatal(err)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || before.CampaignStartsAt == nil || before.CampaignEndsAt == nil || *before.CampaignStartsAt != start || *before.CampaignEndsAt != end {
		t.Fatalf("before: %+v %v", before, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	after, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || after.CampaignStartsAt == nil || after.CampaignEndsAt == nil || *after.CampaignStartsAt != start || *after.CampaignEndsAt != end {
		t.Fatalf("after: %+v %v", after, err)
	}
}
