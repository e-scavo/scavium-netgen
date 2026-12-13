package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3348RejectsInvalidAccountingWindow(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "window.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("window-3348")
	c.CreatedAt = now
	c.UpdatedAt = now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	original, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || original.BudgetWindowStart == nil || original.BudgetWindowEnd == nil {
		t.Fatalf("original: %+v %v", original, err)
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
	for _, tc := range []struct{ start, end any }{
		{"garbage", *original.BudgetWindowEnd},
		{*original.BudgetWindowStart, "garbage"},
		{*original.BudgetWindowEnd, *original.BudgetWindowStart},
		{nil, *original.BudgetWindowEnd},
		{*original.BudgetWindowStart, nil},
		{"2026-01-01T00:00:00+00:00", *original.BudgetWindowEnd},
	} {
		_, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET budget_window_start_3309=?,budget_window_end_3309=? WHERE claim_id=?`, tc.start, tc.end, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted corrupt window: %#v", tc)
		}
	}
	_, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET budget_window_start_3309=?,budget_window_end_3309=? WHERE claim_id=?`, *original.BudgetWindowStart, *original.BudgetWindowEnd, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatalf("restored: %v", err)
	}
}

func TestApproval3349AccountingWindowPersistsAfterRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := testClaim("window-restart-3349")
	c.CreatedAt = now
	c.UpdatedAt = now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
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
	if err != nil {
		t.Fatal(err)
	}
	if before.BudgetWindowStart == nil || before.BudgetWindowEnd == nil || after.BudgetWindowStart == nil || after.BudgetWindowEnd == nil || *before.BudgetWindowStart != *after.BudgetWindowStart || *before.BudgetWindowEnd != *after.BudgetWindowEnd {
		t.Fatalf("window changed across restart: before=%+v after=%+v", before, after)
	}
}
