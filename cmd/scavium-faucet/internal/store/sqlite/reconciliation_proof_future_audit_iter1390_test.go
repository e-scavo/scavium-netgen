package sqlite

import (
	"context"
	"testing"
)

// Iter1389-1390: all linked historical timestamps must be in the past.
// A valid signed payload and matching terminal hashes are insufficient when
// the durable audit trail claims to have observed or written a future event.
func TestProofReader1390RejectsFutureAuditTimestamps(t *testing.T) {
	cases := []struct{ name, query string }{
		{"observation", `UPDATE reconciliation_observations SET observed_at='2999-01-01T00:00:00Z'`},
		{"transaction_created", `UPDATE transactions SET created_at='2999-01-01T00:00:00Z',updated_at='2999-01-02T00:00:00Z'`},
		{"transaction_updated", `UPDATE transactions SET updated_at='2999-01-01T00:00:00Z'`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupConfirmedProof317(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil {
				t.Fatalf("baseline: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, tc.query); err != nil {
				t.Skipf("schema rejects mutation: %v", err)
			}
			if proof, err := s.LoadFencedConfirmationProof(ctx, claim); err == nil || proof != nil {
				t.Fatalf("accepted future audit: %+v %v", proof, err)
			}
		})
	}
}
