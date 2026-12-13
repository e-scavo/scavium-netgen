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

func TestApproval3435BooleanAnd3436CanonicalStatusEvidence(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "approval.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC().Truncate(time.Second)
	c := testClaim("snapshot-integrity-3435")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(3)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %s", err, reason)
	}
	if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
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
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	rows.Close()
	for _, name := range names {
		if _, err = s.db.ExecContext(ctx, `DROP TRIGGER "`+strings.ReplaceAll(name, `"`, ``)+`"`); err != nil {
			t.Fatal(err)
		}
	}
	var original int64
	var statuses string
	if err = s.db.QueryRowContext(ctx, `SELECT wallet_challenge_verified_3309,counted_statuses_json_3320 FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID).Scan(&original, &statuses); err != nil {
		t.Fatal(err)
	}
	// SQLite CHECK blocks non-boolean values before they can reach the reader.
	// Keep reader defense for imported or corrupted databases, and assert
	// the live schema independently rejects such writes.
	for _, bad := range []int64{-1, 2, 100} {
		if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET wallet_challenge_verified_3309=? WHERE claim_id=?`, bad, c.ID); err == nil {
			t.Fatalf("schema accepted invalid wallet boolean %d", bad)
		}
	}
	var preserved int64
	if err = s.db.QueryRowContext(ctx, `SELECT wallet_challenge_verified_3309 FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?`, c.ID).Scan(&preserved); err != nil || preserved != original {
		t.Fatalf("wallet boolean changed after rejected writes: %d %v", preserved, err)
	}
	for _, bad := range []string{`[ "queued" ]`, `["queued"] `} {
		if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET counted_statuses_json_3320=? WHERE claim_id=?`, bad, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted noncanonical status %q", bad)
		}
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE claim_approval_policy_snapshots_3300 SET counted_statuses_json_3320=? WHERE claim_id=?`, statuses, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatalf("restored: %v", err)
	}
}
