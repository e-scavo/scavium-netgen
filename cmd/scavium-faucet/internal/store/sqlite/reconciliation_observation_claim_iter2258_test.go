package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter2258-2259: a trigger cannot rewrite the physical identity or a column
// containing delimiters that previously participated in a flat fingerprint.
// The failed INSERT must roll back both the observation and the trigger write.
func TestObservation2258TypedRequestSnapshot(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"blob_identity", `UPDATE requests SET id=CAST(id AS BLOB) WHERE id='unrelated2258';`},
		{"separator_content", `UPDATE requests SET reason='a|''b' WHERE id='unrelated2258';`},
		{"embedded_nul", `UPDATE requests SET reason=reason||char(0)||'forged' WHERE id='unrelated2258';`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,reason,created_at,updated_at) VALUES ('unrelated2258','0x0000000000000000000000000000000000000001','7','pending','original','2025-01-01T00:00:00Z','2025-01-01T00:00:00Z')`); err != nil {
				t.Fatal(err)
			}
			fence, err := s.AcquireReconciliationFence(ctx, "observation2258", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER observation2258 AFTER INSERT ON reconciliation_observations BEGIN `+tc.mutation+` END`); err != nil {
				t.Fatal(err)
			}
			rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err == nil {
				t.Fatal("request evidence mutation accepted")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("observation not rolled back: %d %v", count, err)
			}
			var reason, idType string
			if err := s.db.QueryRowContext(ctx, `SELECT reason,typeof(id) FROM requests WHERE id='unrelated2258'`).Scan(&reason, &idType); err != nil || reason != "original" || idType != "text" {
				t.Fatalf("request not rolled back: %q %q %v", reason, idType, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2258`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err != nil {
				t.Fatalf("legitimate continuation: %v", err)
			}
		})
	}
}
