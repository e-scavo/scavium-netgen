package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter2255: historical signed evidence for another claim must not be
// silently rewritten by an observation INSERT trigger.
func TestObservation2255RejectsUnrelatedJournalRewrite(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"historical-hash", "tx_hash='0xforged'"},
		{"historical-resolution", "resolved_at='2025-01-01T00:00:00Z'"},
		{"historical-bytes", "signed_tx=x'abcdef'"},
		{"historical-embedded-nul", "tx_hash=tx_hash||char(0)||'forged'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('historical2255','0x0000000000000000000000000000000000000001','1','confirmed','2025-01-01T00:00:00Z','2025-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('historical2255','0x1234',x'0102',1,'0x0000000000000000000000000000000000000001',31337,'2025-01-01T00:00:00Z','2025-01-02T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			fence, err := s.AcquireReconciliationFence(ctx, "observation2255", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `CREATE TRIGGER observation2255 AFTER INSERT ON reconciliation_observations BEGIN UPDATE signed_transaction_attempts SET `+tc.mutation+` WHERE claim_id='historical2255'; END`)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err == nil {
				t.Fatal("historical journal rewrite accepted")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("observation rollback: %d %v", count, err)
			}
			var hash string
			if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id='historical2255'`).Scan(&hash); err != nil || hash != "0x1234" {
				t.Fatalf("historical rollback: %q %v", hash, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2255`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err != nil {
				t.Fatalf("legitimate continuation: %v", err)
			}
		})
	}
}
