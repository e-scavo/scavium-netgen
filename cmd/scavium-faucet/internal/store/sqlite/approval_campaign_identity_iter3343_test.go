package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A mismatch must not masquerade as an old claim with no policy provenance.
// This also verifies that the unmodified transaction retains its real snapshot.
func TestApproval3343CampaignIdentityMismatchFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval-identity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("campaign-identity-3343")
	c.CreatedAt, c.UpdatedAt = now, now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	evidence, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || !evidence.PolicyProvenanceAvailable {
		t.Fatalf("original snapshot: %+v %v", evidence, err)
	}
	// Deliberately corrupt the request's campaign identity, leaving the snapshot
	// untouched. SQLite's normal immutable-snapshot triggers remain enabled.
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET campaign_id='other-campaign-3343' WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
		t.Fatal("mismatched snapshot was silently downgraded")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET campaign_id=? WHERE id=?`, evidence.CampaignID, c.ID); err != nil {
		t.Fatal(err)
	}
	restored, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || !restored.PolicyProvenanceAvailable {
		t.Fatalf("restored snapshot: %+v %v", restored, err)
	}
}
