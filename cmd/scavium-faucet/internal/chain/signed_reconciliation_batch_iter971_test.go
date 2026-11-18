package chain

import (
	"context"
	"strings"
	"testing"
)

// Missing RPC must not suppress journal-level validation diagnostics.
func TestBatch971MissingRPCPreservesJournalValidation(t *testing.T) {
	attempts := []DurableSignedAttempt{
		{ClaimID: "first", Signed: []byte{0xff}, ChainID: 31337},
		{ClaimID: "second", Signed: make([]byte, 129*1024), ChainID: 31337},
	}
	reports := InspectDurableAttempts(context.Background(), nil, attempts, 2)
	if len(reports) != len(attempts) {
		t.Fatalf("reports=%d", len(reports))
	}
	if reports[0].Err == nil || !strings.Contains(reports[0].Err.Error(), "identity") {
		t.Fatalf("first: %+v", reports[0])
	}
	if reports[1].Err == nil || !strings.Contains(reports[1].Err.Error(), "identity") {
		t.Fatalf("second: %+v", reports[1])
	}
	for i, r := range reports {
		if r.Inspection.Confirmed || r.ClaimID != attempts[i].ClaimID {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}
