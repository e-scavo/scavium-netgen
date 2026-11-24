package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2171: malformed internal operator input cannot panic or perform RPC.
func TestFencedObservation2171RejectsNilTokenProvider(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	_, _, err := s.inspectAndRecordSendingObservationWithToken2169(context.Background(), nil, "claim", 1, nil)
	if err == nil || !strings.Contains(err.Error(), "live token provider") {
		t.Fatalf("expected missing token provider rejection, got %v", err)
	}
}
