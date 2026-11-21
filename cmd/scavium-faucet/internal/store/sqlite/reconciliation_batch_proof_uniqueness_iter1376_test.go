package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

// A single persisted observation cannot stand in for two distinct payouts,
// even if both claims are present in a caller-supplied proof inventory.
func TestBatchProof1376RejectsAliasedObservationIDs(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "alias-1376", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	err = s.validateResolvedBatchProofs1372(ctx, *fence, map[string]int64{"claim-a": 17, "claim-b": 17}, 1)
	if err == nil || !strings.Contains(err.Error(), "reused") {
		t.Fatalf("expected aliased proof rejection, got %v", err)
	}
}
