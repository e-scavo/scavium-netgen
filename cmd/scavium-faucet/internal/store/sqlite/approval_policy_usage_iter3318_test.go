package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3318CapturesPreApprovalUsageAndLegacyUnknown(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "usage.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	for i, id := range []string{"usage-first-3318", "usage-second-3318"} {
		claim := testClaim(id)
		claim.TokenID = "native"
		claim.CreatedAt = now
		claim.UpdatedAt = now
		claim.AmountWei = big.NewInt(2)
		_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(20), "", nil, statuses)
		if err != nil || reason != "" {
			t.Fatalf("create %d: %v %q", i, err, reason)
		}
		evidence, err := s.InspectHistoricalPolicyEvidence3297(ctx, id)
		if err != nil || !evidence.UsageEvidenceAvailable || evidence.DailyUsedBeforeWei == nil || *evidence.DailyUsedBeforeWei != big.NewInt(int64(i*2)).String() || evidence.CampaignUsedBeforeWei != nil {
			t.Fatalf("usage %d: %+v %v", i, evidence, err)
		}
	}
	legacy := testClaim("usage-legacy-3318")
	legacy.TokenID = "native"
	legacy.AmountWei = big.NewInt(1)
	if _, err = s.CreateClaim(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, "usage-second-3318")
	if err != nil || !ev.UsageEvidenceAvailable || ev.DailyUsedBeforeWei == nil || *ev.DailyUsedBeforeWei != "2" {
		t.Fatalf("reopen: %+v %v", ev, err)
	}
	old, err := s.InspectHistoricalPolicyEvidence3297(ctx, legacy.ID)
	if err != nil || old.UsageEvidenceAvailable || old.DailyUsedBeforeWei != nil {
		t.Fatalf("legacy: %+v %v", old, err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET daily_used_before_3318='999' WHERE claim_id=?`, "usage-second-3318"); err == nil {
		t.Fatal("snapshot update allowed")
	}
}

// A snapshot produced before migration 040 must remain explicitly unknown,
// even though SQLite adds nullable columns and a default version marker.
func TestApproval3319PreMigrationSnapshotUsageRemainsUnknown(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "legacy-snapshot.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	claim := testClaim("legacy-snapshot-3319")
	claim.TokenID = "native"
	claim.CreatedAt = now
	claim.UpdatedAt = now
	claim.AmountWei = big.NewInt(3)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	// Simulate a row that was written by a pre-040 binary: its usage evidence
	// version is zero. Triggers are only disabled within this isolated test DB.
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER IF EXISTS claim_approval_policy_snapshots_3300_no_update`); err != nil {
		t.Fatal(err)
	}
	// Discover the actual trigger name rather than assuming migration naming.
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='claim_approval_policy_snapshots_3300' AND sql LIKE '%UPDATE%'`)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	rows.Close()
	for _, name := range names {
		if _, err = s.db.ExecContext(ctx, `DROP TRIGGER "`+name+`"`); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET usage_evidence_version_3318=0, daily_used_before_3318=NULL WHERE claim_id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil || !ev.PolicyProvenanceAvailable || ev.UsageEvidenceAvailable || ev.DailyUsedBeforeWei != nil {
		t.Fatalf("pre-migration unknown: %+v %v", ev, err)
	}
}
