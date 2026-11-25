package sqlite

import (
	"testing"
	"time"
)

// The special renewing path may bridge an expired *observed* publication
// only when a separate heartbeat has continuously maintained authority.
func TestPinnedContinuity2526BridgesObservedExpiry(t *testing.T) {
	initial := ReconciliationFence{Owner: "continuous-2526", Generation: 2526, ExpiresAt: time.Now().Add(30 * time.Millisecond)}
	current := initial
	proof := true
	pinned := pinnedRecoveryToken2525(func() ReconciliationFence { return current }, initial, func() bool { return proof })
	time.Sleep(45 * time.Millisecond)
	current.ExpiresAt = time.Now().Add(time.Minute)
	if got := pinned(); got.Generation != initial.Generation {
		t.Fatalf("continuous heartbeat rejected: %+v", got)
	}
}
func TestPinnedContinuity2526LossIsIrreversible(t *testing.T) {
	initial := ReconciliationFence{Owner: "lost-2526", Generation: 2526, ExpiresAt: time.Now().Add(time.Minute)}
	current := initial
	proof := false
	pinned := pinnedRecoveryToken2525(func() ReconciliationFence { return current }, initial, func() bool { return proof })
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("unproved renewal accepted: %+v", got)
	}
	proof = true
	current.ExpiresAt = current.ExpiresAt.Add(time.Minute)
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("lost authority resurrected: %+v", got)
	}
}
func TestPinnedContinuity2526ProviderMismatchLatches(t *testing.T) {
	initial := ReconciliationFence{Owner: "owner-2526", Generation: 2526, ExpiresAt: time.Now().Add(time.Minute)}
	current := initial
	current.Generation++
	pinned := pinnedRecoveryToken2525(func() ReconciliationFence { return current }, initial, func() bool { return true })
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("replacement generation accepted: %+v", got)
	}
	current = initial
	if got := pinned(); got.Generation != 0 {
		t.Fatalf("ABA recovered: %+v", got)
	}
}
