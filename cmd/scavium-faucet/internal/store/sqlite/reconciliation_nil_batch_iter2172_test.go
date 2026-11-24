package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2172: malformed authority callback cannot crash batch reconciliation.
func TestFencedBatch2172RejectsNilTokenProvider(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	_, err := s.reconcileConfirmedSignedTransactionsWithToken2169(context.Background(), nil, 1, nil, 1)
	if err == nil || !strings.Contains(err.Error(), "live token provider") {
		t.Fatalf("expected missing token provider rejection, got %v", err)
	}
}
