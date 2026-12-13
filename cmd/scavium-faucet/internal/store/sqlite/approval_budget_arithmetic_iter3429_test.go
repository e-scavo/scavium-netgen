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

func TestApproval3429BudgetArithmeticCorruption(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	campaign := domain.Campaign{ID: "arith-3429", Name: "Arithmetic", Scope: domain.CampaignScopePublic, BudgetWei: big.NewInt(12), Enabled: true, CreatedAt: now, UpdatedAt: now}
	if _, err = s.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	c := testClaim("arith-3429-claim")
	c.CampaignID = campaign.ID
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	if _, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), campaign.ID, big.NewInt(12), []domain.ClaimStatus{domain.ClaimStatusQueued}); err != nil || reason != "" {
		t.Fatalf("create: %v %s", err, reason)
	}
	if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatalf("original: %v", err)
	}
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
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	for _, name := range names {
		if _, err = s.db.ExecContext(ctx, `DROP TRIGGER "`+strings.ReplaceAll(name, `"`, `""`)+`"`); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ name, col, value string }{{"daily overrun", "daily_used_before_3318", "8"}, {"campaign overrun", "campaign_used_before_3318", "10"}, {"negative daily usage", "daily_used_before_3318", "-1"}, {"negative campaign usage", "campaign_used_before_3318", "-1"}, {"exact boundary daily", "daily_used_before_3318", "7"}, {"exact boundary campaign", "campaign_used_before_3318", "9"}} {
		t.Run(tc.name, func(t *testing.T) {
			var old interface{}
			if err := s.db.QueryRowContext(ctx, "SELECT "+tc.col+" FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", c.ID).Scan(&old); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET "+tc.col+"=? WHERE claim_id=?", tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			_, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
			overrun := strings.Contains(tc.name, "overrun") || strings.Contains(tc.name, "negative")
			if (err != nil) != overrun {
				t.Fatalf("unexpected result %v", err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET "+tc.col+"=? WHERE claim_id=?", old, c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
				t.Fatalf("restored: %v", err)
			}
		})
	}
}
