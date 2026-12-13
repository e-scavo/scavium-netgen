package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A damaged SQLite snapshot cannot coerce an out-of-domain integer into a
// legitimate historical approval decision. Normal CHECK constraints protect
// writes; this verifies the reader also fails closed on damaged evidence.
func TestApproval3342RejectsInvalidBooleanEvidence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval-boolean.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("boolean-3342")
	c.CreatedAt, c.UpdatedAt = now, now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `PRAGMA ignore_check_constraints=ON`); err != nil {
		t.Fatal(err)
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
	for _, col := range []string{"wallet_challenge_verified_3309", "daily_budget_enforced_3313", "campaign_budget_enforced_3313", "invitation_redeemed_3313"} {
		var original int64
		if err := s.db.QueryRowContext(ctx, `SELECT `+col+` FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID).Scan(&original); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET `+col+`=2 WHERE claim_id=?`, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted invalid boolean in %s", col)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET `+col+`=? WHERE claim_id=?`, original, c.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatalf("restored evidence: %v", err)
	}
}
