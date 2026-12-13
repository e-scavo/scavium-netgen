package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A damaged legacy row cannot claim approval-time evidence without the
// matching evidence version. Production triggers remain immutable.
func TestApproval3340RejectsVersionPayloadMismatch(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "version.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("version-3340")
	c.CreatedAt, c.UpdatedAt = now, now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	rows, err := s.db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='claim_approval_policy_snapshots_3300' AND sql LIKE '%UPDATE%'")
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
		if _, err := s.db.ExecContext(ctx, `DROP TRIGGER "`+strings.ReplaceAll(n, `"`, `""`)+`"`); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct{ name, column, value string }{
		{"status-v0-with-payload", "status_evidence_version_3320", "0"},
		{"usage-v0-with-payload", "usage_evidence_version_3318", "0"},
		{"enforcement-v0-with-flags", "enforcement_evidence_version_3313", "0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET "+tc.column+"=? WHERE claim_id=?", tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
				t.Fatal("accepted mismatched version and payload")
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET "+tc.column+"=1 WHERE claim_id=?", c.ID); err != nil {
				t.Fatal(err)
			}
		})
	}
	if _, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err != nil {
		t.Fatalf("restored evidence: %v", err)
	}
}
