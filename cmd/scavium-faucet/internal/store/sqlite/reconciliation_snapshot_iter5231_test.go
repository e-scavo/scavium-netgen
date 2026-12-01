package sqlite

import (
	"context"
	"testing"
)

// A stale snapshot must never authorize a changed durable signed payload.
func TestRecoverySnapshot5231RejectsDurableMutation(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"hash", `UPDATE signed_transaction_attempts SET tx_hash='0xdeadbeef' WHERE claim_id=? AND resolved_at IS NULL`},
		{"payload", `UPDATE signed_transaction_attempts SET signed_tx=x'010203' WHERE claim_id=? AND resolved_at IS NULL`},
		{"nonce", `UPDATE signed_transaction_attempts SET nonce=nonce+1 WHERE claim_id=? AND resolved_at IS NULL`},
		{"sender", `UPDATE signed_transaction_attempts SET sender_address='0xdeadbeef' WHERE claim_id=? AND resolved_at IS NULL`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			attempts, err := s.ListUnresolvedSignedAttempts(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.sql, id); err == nil {
				t.Fatal("durable journal mutation unexpectedly allowed")
			}
			if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
				t.Fatalf("rejected unchanged journal after blocked mutation: %v", err)
			}
		})
	}
}
