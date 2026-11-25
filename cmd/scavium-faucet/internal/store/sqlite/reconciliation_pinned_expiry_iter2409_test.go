package sqlite

import (
	"testing"
	"time"
)

// Iter2409: a provider must not revive a recovery pass after publishing
// an expired lease, even if it subsequently publishes a future expiry.
func TestRecovery2409PinnedTokenLatchesExpiredPublication(t *testing.T) {
	initial := ReconciliationFence{Owner: "expiry-2409", Generation: 2409, ExpiresAt: time.Now().Add(time.Minute)}
	expired := initial
	expired.ExpiresAt = time.Now().Add(-time.Second)
	renewed := initial
	renewed.ExpiresAt = renewed.ExpiresAt.Add(time.Minute)
	calls := 0
	pinned := pinnedRecoveryToken2228(func() ReconciliationFence {
		calls++
		if calls == 1 {
			return expired
		}
		return renewed
	}, initial)
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("expired publication accepted: %+v", got)
	}
	if got := pinned(); got.Generation != 0 || calls != 1 {
		t.Fatalf("expired authority resurrected: %+v calls=%d", got, calls)
	}
}
