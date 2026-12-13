package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestClaim3568LegacyApprovalTimeAndBudget(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy-approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	first := testClaim("legacy-3568-first")
	first.TokenID = "native"
	first.AmountWei = big.NewInt(7)
	first.CreatedAt = now.Add(-48 * time.Hour)
	first.UpdatedAt = now
	_, _, exceeded, err := s.createClaimWithBudget(ctx, first, "legacy-3568-first", "native", start, end, big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("first: %v %v", exceeded, err)
	}
	var approved string
	if err := s.db.QueryRowContext(ctx, `SELECT approved_at FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, first.ID).Scan(&approved); err != nil {
		t.Fatal(err)
	}
	at, err := parseTime(approved)
	if err != nil || at.Before(start) || !at.Before(end) {
		t.Fatalf("approval time: %s %v", approved, err)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(7)) != 0 {
		t.Fatalf("usage %v %v", used, err)
	}
	second := testClaim("legacy-3568-second")
	second.TokenID = "native"
	second.AmountWei = big.NewInt(4)
	_, _, exceeded, err = s.createClaimWithBudget(ctx, second, "legacy-3568-second", "native", start, end, big.NewInt(10), statuses)
	if err != nil || !exceeded {
		t.Fatalf("second: %v %v", exceeded, err)
	}
	saved, err := s.GetClaim(ctx, first.ID)
	if err != nil || !saved.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("created timestamp %v %v", saved.CreatedAt, err)
	}
}

func TestClaim3569LegacySnapshotFailureRollsBack(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy-rollback.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_legacy_3569 BEFORE INSERT ON claim_approval_policy_snapshots_3300 BEGIN SELECT RAISE(ABORT,'reject legacy approval'); END`)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := testClaim("legacy-3569")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, _, err = s.createClaimWithBudget(ctx, c, "legacy-3569", "native", now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err == nil {
		t.Fatal("expected snapshot failure")
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM requests WHERE id=?`, c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("partial claim persisted: %d %v", count, err)
	}
}

func TestClaim3570LegacyHistoricalFallbackAndReplay(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy-fallback.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	old := testClaim("legacy-3570-old")
	old.TokenID = "native"
	old.AmountWei = big.NewInt(3)
	old.CreatedAt = now
	old.UpdatedAt = now
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?)`, old.ID, old.Address.Hex(), old.TokenID, "3", string(domain.ClaimStatusQueued), formatTime(now), formatTime(now))
	if err != nil {
		t.Fatal(err)
	}
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(3)) != 0 {
		t.Fatalf("legacy fallback: %v %v", used, err)
	}
	fresh := testClaim("legacy-3570-new")
	fresh.TokenID = "native"
	fresh.AmountWei = big.NewInt(2)
	_, _, exceeded, err := s.createClaimWithBudget(ctx, fresh, "legacy-3570-new", "native", start, end, big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("fresh: %v %v", exceeded, err)
	}
	_, _, exceeded, err = s.createClaimWithBudget(ctx, fresh, "legacy-3570-new", "native", start, end, big.NewInt(10), statuses)
	if err != nil || exceeded {
		t.Fatalf("replay: %v %v", exceeded, err)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, fresh.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("snapshot count %d %v", count, err)
	}
	used, err = s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(5)) != 0 {
		t.Fatalf("double count: %v %v", used, err)
	}
}
