package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter3426-3427: damaged approval snapshots must never masquerade as an
// authentic campaign eligibility decision. Production immutability triggers
// are removed only inside this isolated corruption fixture.
func TestApproval3426EligibilityEvidenceIntegrity(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	campaign := domain.Campaign{ID: "eligibility-3426", Name: "Original", Scope: domain.CampaignScopePublic, Enabled: true, CreatedAt: now, UpdatedAt: now, StartsAt: &start, EndsAt: &end}
	if _, err = s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	c := testClaim("eligibility-3426-claim")
	c.CampaignID = campaign.ID
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	if _, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, start, end, big.NewInt(100), campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued}); err != nil || reason != "" {
		t.Fatalf("create: %v %s", err, reason)
	}
	rows, err := s.db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='claim_approval_policy_snapshots_3300' AND sql LIKE '%UPDATE%'")
	if err != nil {
		t.Fatal(err)
	}
	var triggers []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		triggers = append(triggers, name)
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	for _, name := range triggers {
		if _, err = s.db.ExecContext(ctx, `DROP TRIGGER "`+strings.ReplaceAll(name, `"`, `""`)+`"`); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct{ name, column, value string }{
		{"unknown branch", "eligibility_branch_3304", "rogue"},
		{"scope mismatch", "campaign_scope", "invite"},
		{"spurious invitation redemption", "invitation_redeemed_3313", "1"},
		{"token mismatch", "campaign_token_id", "other-token"},
		{"approval before start", "campaign_starts_at_3304", formatTime(now.Add(time.Minute))},
		{"approval after end", "campaign_ends_at_3304", formatTime(now.Add(-time.Minute))},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var original interface{}
			if err = s.db.QueryRowContext(ctx, "SELECT "+tc.column+" FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", c.ID).Scan(&original); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET "+tc.column+"=? WHERE claim_id=?", tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
				t.Fatal("corrupt eligibility accepted")
			}
			if _, err = s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET "+tc.column+"=? WHERE claim_id=?", original, c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
				t.Fatalf("restored evidence: %v", err)
			}
		})
	}
}
