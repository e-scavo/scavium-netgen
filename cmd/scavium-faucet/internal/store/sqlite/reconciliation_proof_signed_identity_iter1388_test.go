package sqlite

import (
	"context"
	"testing"
)

// Iter1386-1388: a valid historical confirmation cannot survive a detached
// signed payload or a forged journal identity, even if its persisted tx_hash
// and all terminal confirmation fields remain untouched.
func TestProofReader1388RejectsSignedJournalCorruption(t *testing.T) {
	cases := []struct{ name, query string }{
		{"payload", `UPDATE signed_transaction_attempts SET signed_tx=X'01020304'`},
		{"nonce", `UPDATE signed_transaction_attempts SET nonce=nonce+1`},
		{"chain", `UPDATE signed_transaction_attempts SET chain_id=chain_id+1`},
		{"sender", `UPDATE signed_transaction_attempts SET sender_address='0x1111111111111111111111111111111111111111'`},
		{"prepared_invalid", `UPDATE signed_transaction_attempts SET prepared_at='not-rfc3339'`},
		{"prepared_future", `UPDATE signed_transaction_attempts SET prepared_at='2999-01-01T00:00:00Z'`},
		{"payload_type", `UPDATE signed_transaction_attempts SET signed_tx=CAST(signed_tx AS TEXT)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupConfirmedProof317(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.LoadFencedConfirmationProof(ctx, claim); err != nil {
				t.Fatalf("valid baseline: %v", err)
			}
			if _, err := s.db.ExecContext(ctx, tc.query); err != nil {
				t.Skipf("schema rejected mutation: %v", err)
			}
			if proof, err := s.LoadFencedConfirmationProof(ctx, claim); err == nil || proof != nil {
				t.Fatalf("accepted detached signed journal: %+v, %v", proof, err)
			}
		})
	}
}
