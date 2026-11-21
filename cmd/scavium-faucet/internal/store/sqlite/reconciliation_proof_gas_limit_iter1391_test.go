package sqlite

import (
	"context"
	"testing"
)

// A consistent but forged receipt+terminal gas figure must not exceed the
// immutable limit authorized by the signed EVM payload.
func TestProofReader1391RejectsGasBeyondSignedLimit(t *testing.T) {
	s, claim := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil {
		t.Fatalf("baseline: %v", err)
	}
	for _, query := range []string{
		`UPDATE reconciliation_confirmations SET gas_used=21001`,
		`UPDATE transactions SET gas_used=21001`,
	} {
		if _, err := s.db.ExecContext(ctx, query); err != nil {
			t.Fatalf("tamper: %v", err)
		}
	}
	if proof, err := s.LoadFencedConfirmationProof(ctx, claim); err == nil || proof != nil {
		t.Fatalf("accepted gas exceeding signed limit: %+v %v", proof, err)
	}
	for _, query := range []string{
		`UPDATE reconciliation_confirmations SET gas_used=21000`,
		`UPDATE transactions SET gas_used=21000`,
	} {
		if _, err := s.db.ExecContext(ctx, query); err != nil {
			t.Fatalf("restore: %v", err)
		}
	}
	if _, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil {
		t.Fatalf("restored: %v", err)
	}
}
