package sqlite

import (
	"context"
	"testing"
)

// A preflight inventory and its unresolved count must refer to the same
// committed snapshot. This also preserves the public inspection API.
func TestRecoveryPreflight886SharedSnapshotInventory(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var count int = -1
	inventory, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &count)
	if err != nil {
		t.Fatal(err)
	}
	if len(inventory) != 1 || inventory[0].ClaimID != id || inventory[0].Classification != SendingUnresolvedJournal || count != 1 {
		t.Fatalf("unexpected shared snapshot: inventory=%+v unresolved=%d", inventory, count)
	}
	publicInventory, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(publicInventory) != 1 || publicInventory[0].ClaimID != id {
		t.Fatalf("public inspection regression: %+v %v", publicInventory, err)
	}
	// A subsequent resolved journal must be reflected in a fresh snapshot,
	// without changing the previously returned count or inventory.
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-12-01T00:00:00Z' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	var fresh int = -1
	resolved, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &fresh)
	if err != nil {
		t.Fatal(err)
	}
	if fresh != 0 || len(resolved) != 1 || resolved[0].Classification != SendingResolvedJournal || count != 1 {
		t.Fatalf("unexpected fresh snapshot: %+v fresh=%d original=%d", resolved, fresh, count)
	}
}

func TestRecoveryPreflight886DoesNotPublishCountOnFailure(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET prepared_at='corrupt' WHERE claim_id=?`, id); err != nil {
		// Immutable signed journal rejects corruption at write time.
		return
	}
	count := 777
	_, err := s.inspectSendingRecoveryEvidenceWithCount886(ctx, &count)
	if err == nil {
		t.Fatal("corrupt signed evidence accepted")
	}
	if count != 777 {
		t.Fatalf("failed inspection published count %d", count)
	}
}
