package sqlite

import (
	"context"
	"strings"
	"testing"
)

// Iter2174: the second canonical RPC boundary must fail closed on a missing
// authority provider, without dereferencing the callback or issuing RPC.
func TestRecordedConfirmation2174RejectsMissingLiveToken(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	err := s.resolveRecordedConfirmedInspectionWithToken2173(context.Background(), nil, id, 3, nil, nil, 1)
	if err == nil || !strings.Contains(err.Error(), "live token provider") {
		t.Fatalf("expected missing authority provider error, got %v", err)
	}
	assertPendingWithoutProof320(t, s, id)
}
