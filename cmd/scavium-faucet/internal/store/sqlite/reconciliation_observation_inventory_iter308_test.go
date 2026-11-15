package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
	"time"
)

func TestReconciliationObservationInventory308(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "inventory-308", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
			t.Fatal(err)
		}
	}
	first, err := s.ListReconciliationObservations(ctx, id, 0, 2)
	if err != nil || len(first) != 2 {
		t.Fatalf("first page: %+v %v", first, err)
	}
	second, err := s.ListReconciliationObservations(ctx, id, first[1].ID, 2)
	if err != nil || len(second) != 1 || second[0].ID <= first[1].ID {
		t.Fatalf("second page: %+v %v", second, err)
	}
	if first[0].ReceiptFound || first[0].Confirmed || first[0].Reverted {
		t.Fatal("incorrect RPC flags")
	}
	if _, err := s.ListReconciliationObservations(ctx, id, 0, 101); err == nil {
		t.Fatal("unbounded page accepted")
	}
	if _, err := s.ListReconciliationObservations(ctx, id, -1, 1); err == nil {
		t.Fatal("negative cursor accepted")
	}
}

func TestReconciliationObservationInventoryCorruption308(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"hash", "tx_hash", "CAST(tx_hash AS BLOB)"},
		{"claim-blob", "claim_id", "CAST(claim_id AS BLOB)"},
		{"owner-blob", "fence_owner", "CAST(fence_owner AS BLOB)"},
		{"timestamp-blob", "observed_at", "CAST(observed_at AS BLOB)"},
		{"flags", "confirmed", "2"},
		{"chronology", "observed_at", "'2999-01-01T00:00:00Z'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			ctx := context.Background()
			fence, err := s.AcquireReconciliationFence(ctx, "inventory-308", time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.InspectAndRecordSendingObservation(ctx, &recoveryRPC235{receiptErr: ethereum.NotFound}, id, 2, *fence); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.ExecContext(ctx, "UPDATE reconciliation_observations SET "+tc.column+"="+tc.value+" WHERE claim_id=?", id); err != nil {
				// CHECK constraints are also an acceptable fail-closed outcome.
				return
			}
			if _, err = s.ListReconciliationObservations(ctx, id, 0, 10); err == nil {
				t.Fatal("corrupt evidence accepted")
			}
		})
	}
}
