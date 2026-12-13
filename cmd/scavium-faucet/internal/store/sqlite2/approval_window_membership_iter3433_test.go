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

func TestApproval3433AccountingWindowMustContainApproval(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	c := testClaim("window-3433")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	if _, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}); err != nil || reason != "" {
		t.Fatalf("create: %v %s", err, reason)
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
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
	rows.Close()
	for _, name := range names {
		if _, err = s.db.ExecContext(ctx, `DROP TRIGGER "`+strings.ReplaceAll(name, `"`, ``)+`"`); err != nil {
			t.Fatal(err)
		}
	}
	var start, end string
	if err = s.db.QueryRowContext(ctx, `SELECT budget_window_start_3309,budget_window_end_3309 FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID).Scan(&start, &end); err != nil {
		t.Fatal(err)
	}
	a, _ := time.Parse(time.RFC3339Nano, start)
	b, _ := time.Parse(time.RFC3339Nano, end)
	for _, shift := range []time.Duration{-48 * time.Hour, 48 * time.Hour} {
		if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET budget_window_start_3309=?,budget_window_end_3309=? WHERE claim_id=?`, a.Add(shift).Format(time.RFC3339Nano), b.Add(shift).Format(time.RFC3339Nano), c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted shifted accounting window %s", shift)
		}
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET budget_window_start_3309=?,budget_window_end_3309=? WHERE claim_id=?`, start, end, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatalf("restored: %v", err)
	}
}
