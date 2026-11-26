package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter341-343: every invalid durable journal must fail before RPC or observation.
func TestFencedBatchRejectsCorruptJournal343(t *testing.T) {
	cases := []struct{ name, update string }{
		{"sender-blob", `UPDATE signed_transaction_attempts SET sender_address=CAST(sender_address AS BLOB)`},
		{"hash-blob", `UPDATE signed_transaction_attempts SET tx_hash=CAST(tx_hash AS BLOB)`},
		{"nonce-real", `UPDATE signed_transaction_attempts SET nonce=1.5`},
		{"invalid-prepared-at", `UPDATE signed_transaction_attempts SET prepared_at='not-a-timestamp'`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "journal-corrupt-343", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.update+` WHERE claim_id=?`, id); err != nil {
				// The immutable signed envelope rejects corruption at write time.
				var count int
				if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
					t.Fatalf("unexpected observation after rejected mutation: %d %v", count, err)
				}
				return
			}
			rpc := &reconciliationRPC86{chainID: 31337, receiptErr: ethereum.NotFound}
			summary, err := s.ReconcileConfirmedSignedTransactionsFenced(ctx, rpc, 3, *fence, 1)
			if err == nil || summary.Inspected != 0 || summary.Resolved != 0 {
				t.Fatalf("summary=%+v err=%v", summary, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("observations=%d err=%v", count, err)
			}
			if rpc.sends != 0 {
				t.Fatal("unexpected broadcast")
			}
		})
	}
}
