package sqlite

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// The public queue entrypoints must reject malformed callers without
// touching a persisted payout reservation or panicking in the retry loop.
func TestPayoutMutationEntryPointsInvalidCallers468(t *testing.T) {
	var absent *Store
	closed := &Store{}
	for _, tc := range []struct {
		name string
		run  func(*Store, context.Context) error
	}{
		{"exclusive reservation", func(s *Store, ctx context.Context) error { _, err := s.DequeueOneForPayout(ctx); return err }},
		{"release unsent", func(s *Store, ctx context.Context) error { return s.ReleaseUnsentClaim(ctx, "missing") }},
		{"fail claim", func(s *Store, ctx context.Context) error { return s.Fail(ctx, "missing", "failure", 3) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, s := range []*Store{absent, closed} {
				if err := tc.run(s, context.Background()); err == nil || !strings.Contains(err.Error(), "requires sqlite store") {
					t.Fatalf("missing store: %v", err)
				}
			}
			s, _ := setupSendingRPC235(t)
			defer s.Close()
			if err := tc.run(s, nil); err == nil || !strings.Contains(err.Error(), "requires context") {
				t.Fatalf("nil context: %v", err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if err := tc.run(s, ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("cancelled context: %v", err)
			}
		})
	}
}
