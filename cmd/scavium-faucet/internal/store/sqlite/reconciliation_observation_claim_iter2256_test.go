package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// A diagnostic write may not alter unrelated payouts, even when the current
// claim and every signed attempt remain intact.
func TestObservation2256RejectsUnrelatedClaimRewrite(t *testing.T) {
	for _, tc := range []struct{ name, action string }{
		{"rewrite", "UPDATE requests SET amount_wei='999' WHERE id='unrelated2256';"},
		{"delete", "DELETE FROM requests WHERE id='unrelated2256';"},
		{"insert", "INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('injected2256','0x0000000000000000000000000000000000000001','1','pending','2025-01-01T00:00:00Z','2025-01-01T00:00:00Z');"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('unrelated2256','0x0000000000000000000000000000000000000001','7','pending','2025-01-01T00:00:00Z','2025-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			fence, err := s.AcquireReconciliationFence(ctx, "observation2256", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `CREATE TRIGGER observation2256 AFTER INSERT ON reconciliation_observations BEGIN `+tc.action+` END`)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err == nil {
				t.Fatal("unrelated request mutation accepted")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("observation rollback: %d %v", count, err)
			}
			var amount string
			if err := s.db.QueryRowContext(ctx, `SELECT amount_wei FROM requests WHERE id='unrelated2256'`).Scan(&amount); err != nil || amount != "7" {
				t.Fatalf("request rollback: %q %v", amount, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2256`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err != nil {
				t.Fatalf("legitimate continuation: %v", err)
			}
		})
	}
}
