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

// Direct/legacy writers have no approval policy authority. Never fabricate a
// budget-transaction snapshot merely because the request exists.
func TestApproval3323DirectWriterDoesNotForgeProvenance(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "alternative.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c := testClaim("direct-3323")
	if _, err = s.CreateClaimWithIdempotency(ctx, c, "direct-3323-key"); err != nil {
		t.Fatal(err)
	}
	ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ev.PolicyProvenanceAvailable || ev.ApprovalWriterKind != "" || ev.StatusEvidenceAvailable {
		t.Fatalf("fabricated provenance %+v", ev)
	}
	replay, err := s.CreateClaimWithIdempotency(ctx, c, "direct-3323-key")
	if err != nil || replay.ID != c.ID {
		t.Fatalf("idempotent replay %v %v", replay.ID, err)
	}
	var count int
	if err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM claim_approval_policy_snapshots_3300 WHERE claim_id=?", c.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("direct snapshot count=%d err=%v", count, err)
	}
}

func TestApproval3324CorruptStatusEvidenceFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "corrupt.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("corrupt-3324")
	c.CreatedAt = now
	c.UpdatedAt = now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(100), "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued})
	if err != nil || reason != "" {
		t.Fatalf("create %v %q", err, reason)
	}
	ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || ev.ApprovalWriterKind != "budget_transaction" {
		t.Fatalf("snapshot %+v %v", ev, err)
	}
	// Test-only removal of immutability trigger to emulate an older corrupted DB.
	rows, err := s.db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='claim_approval_policy_snapshots_3300' AND sql LIKE '%UPDATE%'")
	if err != nil {
		t.Fatal(err)
	}
	var triggers []string
	for rows.Next() {
		var name string
		if err = rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		triggers = append(triggers, name)
	}
	rows.Close()
	for _, name := range triggers {
		if _, err = s.db.ExecContext(ctx, "DROP TRIGGER \""+strings.ReplaceAll(name, "\"", "\"\"")+"\""); err != nil {
			t.Fatal(err)
		}
	}
	for _, invalid := range []string{"null", "\"queued\"", "[\"queued\",\"queued\"]", "[\"\"]", "[\"not-a-claim-status\"]"} {
		if _, err = s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET counted_statuses_json_3320=? WHERE claim_id=?", invalid, c.ID); err != nil {
			t.Fatal(err)
		}
		if _, err = s.InspectHistoricalPolicyEvidence3297(ctx, c.ID); err == nil {
			t.Fatalf("accepted invalid status evidence %q", invalid)
		}
	}
}

// A nil accounting filter is allowed only when there is no positive budget to evade.
// This regression covers the writer normalization introduced at iteration 3325.
func TestApproval3326NilStatusesRoundTrip(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "empty-statuses.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := testClaim("empty-statuses-3326")
	c.CreatedAt, c.UpdatedAt = now, now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	_, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(0), "", nil, nil)
	if err != nil || reason != "" {
		t.Fatalf("create: %v %q", err, reason)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	if err != nil || !ev.PolicyProvenanceAvailable || !ev.StatusEvidenceAvailable || ev.CountedStatusesAtApproval != "[]" {
		t.Fatalf("empty filter evidence %+v: %v", ev, err)
	}
}

// Iter3329: JSON whitespace is semantically irrelevant; an empty array with
// whitespace must not be mistaken for missing provenance.
func TestApproval3329WhitespaceEmptyArrayAccepted(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "whitespace.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	now := time.Now().UTC()
	c := testClaim("whitespace-3329")
	c.CreatedAt, c.UpdatedAt = now, now
	c.TokenID = "native"
	c.AmountWei = big.NewInt(1)
	if _, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "", c.TokenID, now.Add(-time.Hour), now.Add(time.Hour), big.NewInt(0), "", nil, nil); err != nil || reason != "" {
		t.Fatalf("create %v %q", err, reason)
	}
	rows, err := s.db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='claim_approval_policy_snapshots_3300' AND sql LIKE '%UPDATE%'")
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
	rows.Close()
	for _, name := range names {
		if _, err := s.db.ExecContext(ctx, "DROP TRIGGER \""+strings.ReplaceAll(name, "\"", "\"\"")+"\""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET counted_statuses_json_3320='[ ]' WHERE claim_id=?", c.ID); err != nil {
		t.Fatal(err)
	}
	ev, err := s.InspectHistoricalPolicyEvidence3297(ctx, c.ID)
	// Iter3490: canonical JSON evidence now rejects whitespace variants.
	// An empty array remains semantically empty but is not canonical as "[ ]".
	if err == nil {
		t.Fatalf("noncanonical empty JSON accepted: %+v", ev)
	}
	// Iter3330: the database itself must reject unknown evidence versions.
	// The reader also checks versions defensively for databases that predate
	// these constraints or have been externally damaged.
	for _, col := range []string{"status_evidence_version_3320", "usage_evidence_version_3318", "enforcement_evidence_version_3313"} {
		if _, err := s.db.ExecContext(ctx, "UPDATE claim_approval_policy_snapshots_3300 SET "+col+"=2 WHERE claim_id=?", c.ID); err == nil {
			t.Fatalf("database accepted unknown evidence version in %s", col)
		}
	}
}
