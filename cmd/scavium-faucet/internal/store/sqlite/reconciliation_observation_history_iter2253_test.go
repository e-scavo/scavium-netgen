package sqlite

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// Iter2253: compare historical physical SQLite types and timestamps as well
// as identity fields. Even a valid-looking replacement must not be accepted.
func TestObservation2253RejectsHistoricalContentAndTypeRewrites(t *testing.T) {
	cases := []struct{ name, assignment string }{
		{"timestamp", "observed_at='2026-01-01T00:00:00Z'"},
		{"hash", "tx_hash='0xdeadbeef'"},
		{"hash-embedded-nul", "tx_hash=tx_hash||char(0)||'forged'"},
		{"physical-type", "fence_owner=CAST(fence_owner AS BLOB)"},
		{"receipt-flag", "receipt_found=1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "observation2253", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err != nil {
				t.Fatal(err)
			}
			var oldID int64
			if err := s.db.QueryRowContext(ctx, `SELECT id FROM reconciliation_observations LIMIT 1`).Scan(&oldID); err != nil {
				t.Fatal(err)
			}
			trigger := `CREATE TRIGGER observation2253 AFTER INSERT ON reconciliation_observations WHEN NEW.id>` + strconv.FormatInt(oldID, 10) + ` BEGIN UPDATE reconciliation_observations SET ` + tc.assignment + ` WHERE id=` + strconv.FormatInt(oldID, 10) + `; END`
			if _, err := s.db.ExecContext(ctx, trigger); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err == nil {
				t.Fatal("historical rewrite accepted")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 1 {
				t.Fatalf("rollback count=%d err=%v", count, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2253`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err != nil {
				t.Fatalf("legitimate continuation: %v", err)
			}
		})
	}
}
