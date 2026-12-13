package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
	"time"
)

// Iter3460-3461: an irrelevant caller-provided campaign budget must not
// contaminate approval provenance when no campaign was selected. Corrupted
// historical evidence must also fail closed after the snapshot is written.
func TestApproval3460NoCampaignCannotClaimCampaignAccounting(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("no-campaign-3460")
	c.CreatedAt = now
	c.UpdatedAt = now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", big.NewInt(7), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	original, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if original.CampaignBudgetWei != nil || original.CampaignUsedBeforeWei != nil || original.CampaignBudgetEnforced {
		t.Fatalf("phantom campaign evidence: %+v", original)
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
		if _, err := s.db.ExecContext(ctx, `DROP TRIGGER "`+strings.ReplaceAll(name, `"`, ``)+`"`); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		column string
		value  any
	}{{"campaign_budget_wei", "7"}, {"campaign_used_before_3318", "1"}} {
		if _, err := s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET "+tc.column+"=? WHERE claim_id=?", tc.value, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted phantom %s", tc.column)
		}
		if _, err := s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET "+tc.column+"=NULL WHERE claim_id=?", c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
			t.Fatalf("restored %s: %v", tc.column, err)
		}
	}
}
