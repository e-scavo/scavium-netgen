package sqlite

import (
	"context"
	"encoding/json"
	"math/big"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestApproval3320CountedStatusesSurviveRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "status.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	claim := testClaim("statuses-3320")
	claim.TokenID = "native"
	claim.CreatedAt = now
	claim.UpdatedAt = now
	claim.AmountWei = big.NewInt(2)
	counted := []domain.ClaimStatus{domain.ClaimStatusQueued, domain.ClaimStatusConfirmed}
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, claim, "", claim.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, counted)
	if err != nil || reason != "" {
		t.Fatalf("create %v %q", err, reason)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, claim.ID)
	if err != nil || !ev.StatusEvidenceAvailable {
		t.Fatalf("evidence %+v %v", ev, err)
	}
	var got []domain.ClaimStatus
	if err = json.Unmarshal([]byte(ev.CountedStatusesAtApproval), &got); err != nil || !reflect.DeepEqual(got, counted) {
		t.Fatalf("status filter %v %v", got, err)
	}
	legacy := testClaim("legacy-statuses-3320")
	if _, err = s.CreateClaim(ctx, legacy); err != nil {
		t.Fatal(err)
	}
	old, err := s.InspectHistoricalPolicyEvidence3297(ctx, legacy.ID)
	if err != nil || old.StatusEvidenceAvailable || old.CountedStatusesAtApproval != "" {
		t.Fatalf("legacy %+v %v", old, err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET counted_statuses_json_3320='[]' WHERE claim_id=?`, claim.ID); err == nil {
		t.Fatal("snapshot update allowed")
	}
}
