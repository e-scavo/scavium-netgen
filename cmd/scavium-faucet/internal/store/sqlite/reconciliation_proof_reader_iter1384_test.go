package sqlite

import (
	"context"
	"testing"
)

// Iter1382-1384: the public historical proof reader must not be weaker than
// the final batch certificate. All mutations below model an independent
// database writer, not an authorized blockchain recovery operation.
func TestProofReader1384RejectsTerminalAuditAndReceiptCorruption(t *testing.T) {
	cases := []struct{ name, query string }{
		{"short_block_hash", `UPDATE reconciliation_confirmations SET block_hash='0x1234'`},
		{"insufficient_gas", `UPDATE reconciliation_confirmations SET gas_used=1`},
		{"zero_block", `UPDATE reconciliation_confirmations SET block_number=0`},
		{"invalid_created", `UPDATE transactions SET created_at='not-a-timestamp'`},
		{"invalid_updated", `UPDATE transactions SET updated_at='not-a-timestamp'`},
		{"inverted_terminal_chronology", `UPDATE transactions SET created_at='2999-01-01T00:00:00Z'`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupConfirmedProof317(t)
			defer s.Close()
			if _, err := s.LoadFencedConfirmationProof(context.Background(), claim); err != nil {
				t.Fatalf("valid baseline: %v", err)
			}
			if _, err := s.db.ExecContext(context.Background(), tc.query); err != nil {
				t.Skipf("schema blocks tampering: %v", err)
			}
			if proof, err := s.LoadFencedConfirmationProof(context.Background(), claim); err == nil || proof != nil {
				t.Fatalf("accepted corrupted proof: %+v, %v", proof, err)
			}
		})
	}
}

func TestProofReader1385RequiresExplicitFinalityDepth(t *testing.T) {
	s, claim := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.LoadFencedConfirmationProofAtDepth1385(ctx, claim, 3); err != nil {
		t.Fatalf("valid finality: %v", err)
	}
	if proof, err := s.LoadFencedConfirmationProofAtDepth1385(ctx, claim, 4); err == nil || proof != nil {
		t.Fatalf("accepted insufficient finality: %+v %v", proof, err)
	}
	for _, invalid := range []uint64{0, ^uint64(0)} {
		if proof, err := s.LoadFencedConfirmationProofAtDepth1385(ctx, claim, invalid); err == nil || proof != nil {
			t.Fatalf("accepted invalid depth %d: %+v %v", invalid, proof, err)
		}
	}
}
