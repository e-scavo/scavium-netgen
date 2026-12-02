package sqlite

import (
	"context"
	"errors"
	"testing"
)

// Invalid durable chronology is a non-retryable token/campaign state conflict,
// not an infrastructure outage. The nonce remains available after rejection.
func TestExtraordinary5485ChronologyIsStateConflict(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"token-creation", `UPDATE faucet_tokens SET created_at='not-a-time' WHERE id='extra5344'`},
		{"campaign-update", `UPDATE campaigns SET updated_at='invalid-time' WHERE id='camp5344'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, pub, _, approval, signature, at := setupExtraordinary5344(t)
			defer s.Close()
			if _, err := s.db.Exec(tc.mutation); err != nil {
				t.Fatal(err)
			}
			err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, approval, signature, at)
			if !errors.Is(err, ErrExtraordinaryRevocationConflict) {
				t.Fatalf("invalid durable chronology must be state conflict, got %v", err)
			}
			assertNoExtraordinaryWrites5345(t, s)
		})
	}
}
