package sqlite

import (
	"context"
	"testing"
)

// Iter2175: malformed/canceled internal invocations must not call the live
// authority provider. This matters when the provider synchronizes with a
// heartbeat or consults state that must not be touched after cancellation.
func TestRecordedConfirmation2175InvalidBoundarySkipsAuthorityCallback(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	for _, tc := range []struct {
		name  string
		store *Store
		ctx   context.Context
	}{
		{"nil-store", nil, context.Background()},
		{"nil-context", s, nil},
		{"canceled", s, func() context.Context { ctx, cancel := context.WithCancel(context.Background()); cancel(); return ctx }()},
		{"invalid-rpc", s, context.Background()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := tc.store.resolveRecordedConfirmedInspectionWithToken2173(tc.ctx, nil, id, 3, func() ReconciliationFence { calls++; return ReconciliationFence{} }, nil, 1)
			if err == nil {
				t.Fatal("invalid recovery accepted")
			}
			if calls != 0 {
				t.Fatalf("authority provider called %d times", calls)
			}
			assertPendingWithoutProof320(t, s, id)
		})
	}
}
