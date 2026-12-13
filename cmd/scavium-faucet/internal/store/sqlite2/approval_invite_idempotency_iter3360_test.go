package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// The idempotency lookup precedes invitation redemption in the write transaction.
// A retry after a committed response must not consume the invitation twice.
func TestApproval3360InviteIdempotentReplayAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "invite-replay.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	campaign := "invite-replay-3360"
	code := "invite-replay-code-3360"
	if _, err = s.CreateCampaign(ctx, domain.Campaign{ID: campaign, Name: "Replay", Scope: domain.CampaignScopeInvite, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateInvitationCode(ctx, domain.InvitationCode{Code: code, CampaignID: campaign, Enabled: true, MaxUses: 1}); err != nil {
		t.Fatal(err)
	}
	c := testClaim("invite-replay-3360")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(2)
	c.CampaignID = campaign
	c.InvitationCode = code
	now := time.Now().UTC()
	approve := func(s *Store, c domain.Claim, key string) (domain.Claim, string, error) {
		got, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, key, c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, c.CampaignID, nil, nil)
		return got, reason, err
	}
	first, reason, err := approve(s, c, "replay-key-3360")
	if err != nil || reason != "" {
		t.Fatalf("first %q %v", reason, err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	replay, reason, err := approve(s, c, "replay-key-3360")
	if err != nil || reason != "" || replay.ID != first.ID {
		t.Fatalf("replay id=%s reason=%q err=%v", replay.ID, reason, err)
	}
	var uses, requests, snapshots int
	if err = s.db.QueryRowContext(ctx, "SELECT uses FROM invitation_codes WHERE code=?", code).Scan(&uses); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE campaign_id=?", campaign).Scan(&requests); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", c.ID).Scan(&snapshots); err != nil {
		t.Fatal(err)
	}
	if uses != 1 || requests != 1 || snapshots != 1 {
		t.Fatalf("uses=%d requests=%d snapshots=%d", uses, requests, snapshots)
	}
}

// A conflicting key cannot be used to bypass an exhausted invitation or
// silently return another claimant's approved request.
func TestApproval3361InviteConflictingIdempotencyKeyDoesNotMutate(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "invite-conflict.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	campaign := "invite-conflict-3361"
	code := "invite-conflict-code-3361"
	if _, err = s.CreateCampaign(ctx, domain.Campaign{ID: campaign, Name: "Conflict", Scope: domain.CampaignScopeInvite, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateInvitationCode(ctx, domain.InvitationCode{Code: code, CampaignID: campaign, Enabled: true, MaxUses: 1}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approve := func(suffix string) (string, error) {
		c := testClaim(suffix)
		c.TokenID = "native"
		c.AmountWei = big.NewInt(2)
		if suffix == "second-conflict-3361" {
			c.AmountWei = big.NewInt(3)
		}
		c.CampaignID = campaign
		c.InvitationCode = code
		_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "same-key-3361", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, c.CampaignID, nil, nil)
		return reason, err
	}
	if reason, err := approve("first-conflict-3361"); err != nil || reason != "" {
		t.Fatalf("first %q %v", reason, err)
	}
	if reason, err := approve("second-conflict-3361"); err != nil || reason != "idempotency_key_conflict" {
		t.Fatalf("conflict %q %v", reason, err)
	}
	var uses, n int
	if err = s.db.QueryRowContext(ctx, "SELECT uses FROM invitation_codes WHERE code=?", code).Scan(&uses); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE campaign_id=?", campaign).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if uses != 1 || n != 1 {
		t.Fatalf("uses=%d requests=%d", uses, n)
	}
}

// Two independent SQLite handles must serialize redemption of the same
// single-use invitation. Only one approval and one snapshot may commit.
func TestApproval3362InviteConcurrentIndependentHandles(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "invite-concurrent.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	campaign := "invite-concurrent-3362"
	code := "invite-concurrent-code-3362"
	if _, err = first.CreateCampaign(ctx, domain.Campaign{ID: campaign, Name: "Concurrent", Scope: domain.CampaignScopeInvite, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err = first.CreateInvitationCode(ctx, domain.InvitationCode{Code: code, CampaignID: campaign, Enabled: true, MaxUses: 1}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	type result struct {
		reason string
		err    error
	}
	results := make(chan result, 2)
	for i, s := range []*Store{first, second} {
		c := testClaim(fmt.Sprintf("concurrent-invite-3362-%d", i))
		c.TokenID = "native"
		c.AmountWei = big.NewInt(2)
		c.CampaignID = campaign
		c.InvitationCode = code
		go func(store *Store, claim domain.Claim) {
			_, _, reason, err := store.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, claim.CampaignID, nil, nil)
			results <- result{reason, err}
		}(s, c)
	}
	accepted, rejected := 0, 0
	for i := 0; i < 2; i++ {
		r := <-results
		if r.err != nil {
			t.Fatal(r.err)
		}
		switch r.reason {
		case "":
			accepted++
		case "invalid_invitation_code":
			rejected++
		default:
			t.Fatalf("unexpected %q", r.reason)
		}
	}
	var uses, n, snapshots int
	if err = first.db.QueryRowContext(ctx, "SELECT uses FROM invitation_codes WHERE code=?", code).Scan(&uses); err != nil {
		t.Fatal(err)
	}
	if err = first.db.QueryRowContext(ctx, "SELECT count(*) FROM requests WHERE campaign_id=?", campaign).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if err = first.db.QueryRowContext(ctx, "SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE campaign_id=?", campaign).Scan(&snapshots); err != nil {
		t.Fatal(err)
	}
	if accepted != 1 || rejected != 1 || uses != 1 || n != 1 || snapshots != 1 {
		t.Fatalf("accepted=%d rejected=%d uses=%d requests=%d snapshots=%d", accepted, rejected, uses, n, snapshots)
	}
}
