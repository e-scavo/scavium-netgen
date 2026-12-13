package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A failure after invitation redemption but before commit must roll back
// the redemption, request and immutable policy evidence as one transaction.
func TestApproval3363InviteSnapshotFailureRollsBackRedemption(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "invite-rollback.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	campaign, code := "invite-rollback-3363", "invite-code-3363"
	if _, err = s.CreateCampaign(ctx, domain.Campaign{ID: campaign, Name: "Rollback", Scope: domain.CampaignScopeInvite, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateInvitationCode(ctx, domain.InvitationCode{Code: code, CampaignID: campaign, Enabled: true, MaxUses: 1}); err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_snapshot_3363 BEFORE INSERT ON claim_approval_policy_snapshots_3300 BEGIN SELECT RAISE(ABORT, 'forced snapshot failure'); END`)
	if err != nil {
		t.Fatal(err)
	}
	c := testClaim("invite-rollback-3363")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	c.CampaignID = campaign
	c.InvitationCode = code
	now := time.Now().UTC()
	_, _, _, err = s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "rollback-key-3363", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, c.CampaignID, nil, nil)
	if err == nil {
		t.Fatal("snapshot insertion failure was not propagated")
	}
	check := func(wantUses, wantClaims, wantSnapshots int) {
		t.Helper()
		var uses, claims, snapshots int
		if e := s.db.QueryRowContext(ctx, "SELECT uses FROM invitation_codes WHERE code=?", code).Scan(&uses); e != nil {
			t.Fatal(e)
		}
		if e := s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE campaign_id=?", campaign).Scan(&claims); e != nil {
			t.Fatal(e)
		}
		if e := s.db.QueryRowContext(ctx, "SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", c.ID).Scan(&snapshots); e != nil {
			t.Fatal(e)
		}
		if uses != wantUses || claims != wantClaims || snapshots != wantSnapshots {
			t.Fatalf("uses=%d claims=%d snapshots=%d; want %d/%d/%d", uses, claims, snapshots, wantUses, wantClaims, wantSnapshots)
		}
	}
	check(0, 0, 0)
	if _, err = s.db.ExecContext(ctx, "DROP TRIGGER reject_snapshot_3363"); err != nil {
		t.Fatal(err)
	}
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "rollback-key-3363", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, c.CampaignID, nil, nil)
	if err != nil || reason != "" {
		t.Fatalf("retry reason=%q err=%v", reason, err)
	}
	check(1, 1, 1)
}
