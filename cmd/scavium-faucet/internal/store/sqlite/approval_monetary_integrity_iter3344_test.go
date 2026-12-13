package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3344RejectsMalformedMonetaryEvidence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "monetary-3344.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("monetary-3344")
	c.CreatedAt, c.UpdatedAt = now, now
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
	for _, tc := range []struct{ column, value string }{{"daily_budget_wei", "-1"}, {"daily_budget_wei", "01"}, {"daily_budget_wei", "1.0"}, {"daily_used_before_3318", "abc"}, {"campaign_used_before_3318", "+5"}} {
		var old any
		if err := s.db.QueryRowContext(ctx, `SELECT `+tc.column+` FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID).Scan(&old); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET `+tc.column+`=? WHERE claim_id=?`, tc.value, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted corrupt %s=%q", tc.column, tc.value)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET `+tc.column+`=? WHERE claim_id=?`, old, c.ID); err != nil {
			t.Fatal(err)
		}
	}
	restored, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || !restored.PolicyProvenanceAvailable {
		t.Fatalf("restored: %+v %v", restored, err)
	}
}
