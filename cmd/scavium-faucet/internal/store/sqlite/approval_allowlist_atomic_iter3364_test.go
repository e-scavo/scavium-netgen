package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A failure after allowlist authorization must not persist a request without
// its immutable approval-time policy snapshot; a retry must remain possible.
func TestApproval3364AllowlistSnapshotFailureRollsBack(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "allow-rollback.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := "allow-rollback-3364"
	c := testClaim("allow-rollback-claim-3364")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	c.CampaignID = id
	if _, err = s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Allow rollback", Scope: domain.CampaignScopeAllowlist, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err = s.AddCampaignAllowlistEntry(ctx, domain.CampaignAllowlistEntry{CampaignID: id, Address: c.Address}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_allow_snapshot_3364 BEFORE INSERT ON claim_approval_policy_snapshots_3300 BEGIN SELECT RAISE(ABORT,'forced snapshot failure'); END`); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approve := func() (string, error) {
		_, _, reason, e := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "allow-key-3364", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, id, nil, nil)
		return reason, e
	}
	if _, err = approve(); err == nil {
		t.Fatal("expected snapshot insertion failure")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", c.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("request after rollback: %d %v", n, err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", c.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("snapshot after rollback: %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, "DROP TRIGGER reject_allow_snapshot_3364"); err != nil {
		t.Fatal(err)
	}
	if reason, e := approve(); e != nil || reason != "" {
		t.Fatalf("retry reason=%q err=%v", reason, e)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", c.ID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("snapshot after retry: %d %v", n, err)
	}
}

// A rejected allowlist attempt must not reserve an idempotency key, allowing
// the same economic operation to succeed once the address becomes eligible.
func TestApproval3365AllowlistDenialDoesNotPoisonIdempotency(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "allow-denial.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	id := "allow-denial-3365"
	c := testClaim("allow-denial-claim-3365")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	c.CampaignID = id
	if _, err = s.CreateCampaign(ctx, domain.Campaign{ID: id, Name: "Allow denial", Scope: domain.CampaignScopeAllowlist, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approve := func(s *Store) (string, error) {
		_, _, reason, e := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "allow-key-3365", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, id, nil, nil)
		return reason, e
	}
	if reason, e := approve(s); e != nil || reason != "invalid_campaign" {
		t.Fatalf("denial reason=%q err=%v", reason, e)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err = s.AddCampaignAllowlistEntry(ctx, domain.CampaignAllowlistEntry{CampaignID: id, Address: c.Address}); err != nil {
		t.Fatal(err)
	}
	if reason, e := approve(s); e != nil || reason != "" {
		t.Fatalf("retry reason=%q err=%v", reason, e)
	}
	var requests, snapshots int
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE id=?", c.ID).Scan(&requests); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", c.ID).Scan(&snapshots); err != nil {
		t.Fatal(err)
	}
	if requests != 1 || snapshots != 1 {
		t.Fatalf("requests=%d snapshots=%d", requests, snapshots)
	}
}
