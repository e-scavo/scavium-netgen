package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter2254: an observation cannot be committed against a rewritten payout
// destination, amount, token, or creation timestamp even if the journal is intact.
func TestObservation2254RejectsClaimPayloadRewrite(t *testing.T) {
	cases := []struct{ name, mutation string }{
		{"destination", "address='0x0000000000000000000000000000000000000001'"},
		{"amount", "amount_wei='999999999'"},
		{"token", "token_id='forged-token'"},
		{"creation", "created_at='2020-01-01T00:00:00Z'"},
		{"idempotency", "idempotency_key='forged-key'"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "observation2254", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			var original string
			if err := s.db.QueryRowContext(ctx, `SELECT amount_wei FROM requests WHERE id=?`, claim).Scan(&original); err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `CREATE TRIGGER observation2254 AFTER INSERT ON reconciliation_observations BEGIN UPDATE requests SET `+tc.mutation+` WHERE id=NEW.claim_id; END`)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err == nil {
				t.Fatal("rewritten claim accepted")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("observation rollback: %d %v", count, err)
			}
			var current string
			if err := s.db.QueryRowContext(ctx, `SELECT amount_wei FROM requests WHERE id=?`, claim).Scan(&current); err != nil || current != original {
				t.Fatalf("claim rollback: %q %v", current, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2254`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err != nil {
				t.Fatalf("legitimate continuation: %v", err)
			}
		})
	}
}
