package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3300SnapshotImmutableAcrossCampaignMutationAndRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "policy.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	_, err = s.CreateCampaign(ctx, domain.Campaign{ID: "policy-3300", Name: "Before", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(500), Enabled: true, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	c := testClaim("policy-claim-3300")
	c.CampaignID = "policy-3300"
	c.TokenID = "native"
	c.AmountWei = big.NewInt(25)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), c.CampaignID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	before, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !before.PolicyProvenanceAvailable || before.CampaignScope != "public" || before.CampaignBudgetWei == nil || *before.CampaignBudgetWei != "500" || before.DailyBudgetWei == nil || *before.DailyBudgetWei != "100" {
		t.Fatalf("snapshot: %+v", before)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET campaign_scope='invite' WHERE claim_id=?`, c.ID); err == nil {
		t.Fatal("snapshot update allowed")
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID); err == nil {
		t.Fatal("snapshot delete allowed")
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE campaigns SET scope='invite',budget_wei='9000' WHERE id=?`, c.CampaignID); err != nil {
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
	after, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !after.PolicyProvenanceAvailable || after.CampaignScope != before.CampaignScope || *after.CampaignBudgetWei != *before.CampaignBudgetWei || *after.DailyBudgetWei != *before.DailyBudgetWei {
		t.Fatalf("changed across restart: %+v %+v", before, after)
	}
}

func TestApproval3301SnapshotRollbackAndIdempotency(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "rollback.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("policy-claim-3301")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(15)
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_snapshot_3301 BEFORE INSERT ON claim_approval_policy_snapshots_3300 BEGIN SELECT RAISE(ABORT,'reject snapshot'); END`)
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "idem-3301", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err == nil {
		t.Fatal("snapshot failure did not rollback claim")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM requests WHERE id=?`, c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial claim persisted: %v %d", err, count)
	}
	_, err = s.db.ExecContext(ctx, `DROP TRIGGER reject_snapshot_3301`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "idem-3301", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
		if err != nil || reason != "" {
			t.Fatalf("idempotent %d: %v %q", i, err, reason)
		}
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("snapshot count %v %d", err, count)
	}
}
