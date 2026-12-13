package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3346OriginalTimestampIntegrity(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval-time.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("approval-time-3346")
	c.CreatedAt, c.UpdatedAt = now, now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || !before.PolicyProvenanceAvailable || before.ApprovedAtOriginal == "" {
		t.Fatalf("original: %+v %v", before, err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='claim_approval_policy_snapshots_3300' AND sql LIKE '%UPDATE%'`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		names = append(names, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	for _, n := range names {
		if _, err := s.db.ExecContext(ctx, `DROP TRIGGER "`+n+`"`); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"not-a-date", "2026-01-01T12:00:00+02:00", "2026-01-01T12:00:00Zgarbage"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET approved_at=? WHERE claim_id=?`, bad, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted invalid approval time %q", bad)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET approved_at=? WHERE claim_id=?`, before.ApprovedAtOriginal, c.ID); err != nil {
		t.Fatal(err)
	}
	after, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || after.ApprovedAtOriginal != before.ApprovedAtOriginal {
		t.Fatalf("restore: %+v %v", after, err)
	}
}

func TestApproval3347TimestampSurvivesRestartAndLegacyRemainsUnknown(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "approval-restart.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := testClaim("approval-restart-3347")
	c.CreatedAt, c.UpdatedAt = now, now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	legacy := testClaim("legacy-time-3347")
	if _, err := s.CreateClaim(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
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
	if err != nil || !after.PolicyProvenanceAvailable || after.ApprovedAtOriginal != before.ApprovedAtOriginal {
		t.Fatalf("restart: %+v %v", after, err)
	}
	old, err := s.InspectHistoricalPolicyEvidence3297(ctx, legacy.ID)
	if err != nil || old.PolicyProvenanceAvailable || old.ApprovedAtOriginal != "" {
		t.Fatalf("legacy: %+v %v", old, err)
	}
}
