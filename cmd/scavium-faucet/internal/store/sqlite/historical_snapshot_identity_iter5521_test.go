package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// PX1.3: an immutable request-time recipient is part of payout evidence.
// A malformed recipient must not be presented as a trusted historical
// snapshot, regardless of whether policy provenance existed in that era.
func TestHistorical5521LegacyRecipientEvidenceFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "legacy-recipient.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const id = "historical-5521"
	const address = "0x1234567890123456789012345678901234567890"
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?, ?,'123','native','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, id, address); err != nil {
		t.Fatal(err)
	}
	for _, mutated := range []string{"", "0x1234", "not-an-address", "0xzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz"} {
		t.Run(mutated, func(t *testing.T) {
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address=? WHERE id=?`, mutated, id); err != nil {
				t.Fatalf("fixture mutation: %v", err)
			}
			if out, err := s.InspectHistoricalPolicyEvidence3297(ctx, id); err == nil {
				t.Fatalf("corrupt historical recipient %q accepted: %+v", mutated, out)
			}
		})
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address=? WHERE id=?`, address, id); err != nil {
		t.Fatal(err)
	}
	if out, err := s.InspectHistoricalPolicyEvidence3297(ctx, id); err != nil || out.Address != address || out.PolicyProvenanceAvailable {
		t.Fatalf("valid legacy recipient %+v %v", out, err)
	}
}
