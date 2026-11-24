package sqlite

import (
	"context"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// A trigger cannot extend its own authority merely because the final live
// fence validation accepts a later expiry for legitimate external renewals.
func TestObservation2264RejectsTriggerFenceExtension(t *testing.T) {
	s, claim := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "observation2264", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var original string
	if err := s.db.QueryRowContext(ctx, `SELECT expires_at FROM reconciliation_fence WHERE id=1`).Scan(&original); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER observation2264 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_fence SET expires_at='2099-01-01T00:00:00Z' WHERE id=1; END`); err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err == nil {
		t.Fatal("trigger-side authority extension accepted")
	}
	var expiry string
	if err := s.db.QueryRowContext(ctx, `SELECT expires_at FROM reconciliation_fence WHERE id=1`).Scan(&expiry); err != nil || expiry != original {
		t.Fatalf("fence rollback: %q %v", expiry, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("observation rollback: %d %v", count, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2264`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err != nil {
		t.Fatalf("legitimate continuation: %v", err)
	}
}

// Iter2265: do not special-case an obviously distant future expiry. The
// authority snapshot must reject any trigger-side modification, including a
// tiny extension and a physically different SQLite storage class.
func TestObservation2265RejectsFenceExpiryMutationVariants(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"nanosecond-extension", "expires_at='2099-01-01T00:00:00.000000001Z'"},
		{"equivalent-offset", "expires_at='2099-01-01T01:00:00+01:00'"},
		{"blob-expiry", "expires_at=CAST('2099-01-01T00:00:00Z' AS BLOB)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "observation2265", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER observation2265 AFTER INSERT ON reconciliation_observations BEGIN UPDATE reconciliation_fence SET `+tc.mutation+` WHERE id=1; END`); err != nil {
				t.Fatal(err)
			}
			rpc := &recoveryRPC235{receiptErr: ethereum.NotFound}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err == nil {
				t.Fatal("mutated authority accepted")
			}
			var count int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_observations`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("rollback: %d %v", count, err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER observation2265`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.InspectAndRecordSendingObservation(ctx, rpc, claim, 2, *fence); err != nil {
				t.Fatalf("successor: %v", err)
			}
		})
	}
}
