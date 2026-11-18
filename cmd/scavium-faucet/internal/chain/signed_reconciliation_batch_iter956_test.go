package chain

import (
	"context"
	"errors"
	"testing"
)

// Iter956: a canceled batch retains one diagnostic row per durable attempt,
// without consulting RPC or silently dropping later entries.
func TestBatch956CanceledContextRetainsAllAttempts(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	attempts := []DurableSignedAttempt{{ClaimID: "one"}, {ClaimID: "two"}, {ClaimID: "three"}}
	reports := InspectDurableAttempts(ctx, nil, attempts, 3)
	if len(reports) != len(attempts) {
		t.Fatalf("reports=%d", len(reports))
	}
	for i, r := range reports {
		if r.ClaimID != attempts[i].ClaimID || !errors.Is(r.Err, context.Canceled) {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}

func TestBatch957NilContextRetainsAllAttempts(t *testing.T) {
	attempts := []DurableSignedAttempt{{ClaimID: "one"}, {ClaimID: "two"}}
	reports := InspectDurableAttempts(nil, nil, attempts, 3)
	if len(reports) != len(attempts) {
		t.Fatalf("reports=%d", len(reports))
	}
	for i, r := range reports {
		if r.ClaimID != attempts[i].ClaimID || r.Err == nil {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}
