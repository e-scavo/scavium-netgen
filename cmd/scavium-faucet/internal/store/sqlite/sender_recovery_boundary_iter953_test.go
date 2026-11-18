package sqlite

import (
	"context"
	"errors"
	"math"
	"testing"
)

// Iter953: invalid caller boundaries must not write observations or call RPC.
func TestSender953ReadOnlyInspectionRejectsInvalidBoundaries(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, tc := range []struct {
		name          string
		ctx           context.Context
		claim         string
		confirmations uint64
	}{
		{"empty-claim", context.Background(), "", 3},
		{"zero-confirmations", context.Background(), claim, 0},
		{"unrepresentable-confirmations", context.Background(), claim, math.MaxUint64},
		{"nil-context", nil, claim, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpc := recovery913Canonical(hash)
			if _, err := s.InspectUnresolvedSendingOnChain(tc.ctx, rpc, tc.claim, tc.confirmations); err == nil {
				t.Fatal("invalid boundary accepted")
			}
			if rpc.sends != 0 {
				t.Fatalf("broadcasts=%d", rpc.sends)
			}
			recovery913Counts(t, s, claim, 0, 1)
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	rpc := recovery913Canonical(hash)
	if _, err := s.InspectUnresolvedSendingOnChain(ctx, rpc, claim, 3); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context: %v", err)
	}
	recovery913Counts(t, s, claim, 0, 1)
}
