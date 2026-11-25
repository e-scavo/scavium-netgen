package sqlite

import (
	"testing"
	"time"
)

// A continuously renewed lease may bridge a stale observation, but the
// initial authority must be live when the recovery pass is pinned.
func TestPinnedContinuity2540CannotReviveExpiredInitialToken(t *testing.T) {
	for _, expiry := range []time.Time{time.Time{}, time.Now().Add(-time.Second)} {
		initial := ReconciliationFence{Owner: "expired-2540", Generation: 2540, ExpiresAt: expiry}
		current := initial
		current.ExpiresAt = time.Now().Add(time.Hour)
		calls := 0
		pinned := pinnedRecoveryToken2525(func() ReconciliationFence { calls++; return current }, initial, func() bool { return true })
		if got := pinned(); got.Generation != 0 {
			t.Fatalf("expired initial token revived: %+v", got)
		}
		if calls != 0 {
			t.Fatalf("provider invoked after invalid initial authority: %d", calls)
		}
		if got := pinned(); got.Generation != 0 {
			t.Fatalf("invalid authority revived on retry: %+v", got)
		}
	}
}

func TestPinnedContinuity2541RejectsMalformedInitialIdentity(t *testing.T) {
	for _, initial := range []ReconciliationFence{
		{Owner: "", Generation: 2541, ExpiresAt: time.Now().Add(time.Minute)},
		{Owner: "invalid-2541", Generation: 0, ExpiresAt: time.Now().Add(time.Minute)},
	} {
		providerCalls := 0
		pinned := pinnedRecoveryToken2525(func() ReconciliationFence {
			providerCalls++
			return ReconciliationFence{Owner: "valid-2541", Generation: 2541, ExpiresAt: time.Now().Add(time.Hour)}
		}, initial, func() bool { return true })
		if got := pinned(); got.Generation != 0 {
			t.Fatalf("malformed initial identity revived: %+v", got)
		}
		if providerCalls != 0 {
			t.Fatalf("consulted provider after invalid initial identity")
		}
	}
}
