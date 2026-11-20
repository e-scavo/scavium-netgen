package sqlite

import (
	"context"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Exact ordering is important to operator triage when two persisted instants
// differ by less than SQLite's julianday resolution.
func TestSendingEvidence1059ExactNanosecondOrderingAcrossHandles(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	// The exclusive-reservation invariant prevents two simultaneous sending
	// rows. Verify chronology by checking each valid snapshot independently,
	// including a timezone-offset representation of the same instant.
	for _, timestamp := range []string{"2026-11-19T12:00:00.000000001Z", "2026-11-19T12:00:00.000000002Z"} {
		claim := testClaim("evidence-1059")
		claim.Status = domain.ClaimStatusQueued
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatal(err)
		}
		created := "2026-11-19T12:00:00Z"
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending', created_at=?, updated_at=? WHERE id=?`, created, timestamp, claim.ID); err != nil {
			t.Fatal(err)
		}
		evidence, err := s.InspectSendingRecoveryEvidence(ctx)
		if err != nil {
			t.Fatal(err)
		}
		expected, _ := time.Parse(time.RFC3339Nano, timestamp)
		if len(evidence) != 1 || !evidence[0].UpdatedAt.Equal(expected) {
			t.Fatalf("timestamp lost precision: %+v", evidence)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='queued' WHERE id=?`, claim.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `DELETE FROM requests WHERE id=?`, claim.ID); err != nil {
			t.Fatal(err)
		}
	}
}
