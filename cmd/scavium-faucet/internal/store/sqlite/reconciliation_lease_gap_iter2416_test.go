package sqlite

import (
	"testing"
	"time"
)

// Iter2416: even a monotonic expiry extension from the same lease generation
// cannot retroactively authorize work performed after its old expiry.
func TestRecovery2416ExpiredPriorPublicationCannotRenew(t *testing.T) {
	old := ReconciliationFence{Owner: "lease-gap-2416", Generation: 2416, ExpiresAt: time.Now().Add(-time.Nanosecond)}
	renewed := old
	renewed.ExpiresAt = time.Now().Add(time.Hour)
	calls := 0
	pinned := pinnedRecoveryToken2228(func() ReconciliationFence { calls++; return renewed }, old)
	if got := pinned(); got.Generation != 0 || calls != 0 {
		t.Fatalf("expired lease revived: %+v provider calls=%d", got, calls)
	}
	if got := pinned(); got.Generation != 0 || calls != 0 {
		t.Fatalf("lost lease revived: %+v provider calls=%d", got, calls)
	}
}

func TestRecovery2416LivePriorPublicationMayRenew(t *testing.T) {
	old := ReconciliationFence{Owner: "lease-live-2416", Generation: 2416, ExpiresAt: time.Now().Add(time.Minute)}
	renewed := old
	renewed.ExpiresAt = old.ExpiresAt.Add(time.Minute)
	pinned := pinnedRecoveryToken2228(func() ReconciliationFence { return renewed }, old)
	if got := pinned(); got.Generation != old.Generation || !got.ExpiresAt.Equal(renewed.ExpiresAt) {
		t.Fatalf("valid renewal rejected: %+v", got)
	}
}

// Iter2417: a blocking provider cannot bridge a lease expiry by returning a
// later deadline after the old deadline has already elapsed.
func TestRecovery2417ProviderReturnsAfterPriorExpiry(t *testing.T) {
	old := ReconciliationFence{Owner: "lease-provider-2417", Generation: 2417, ExpiresAt: time.Now().Add(30 * time.Millisecond)}
	renewed := old
	renewed.ExpiresAt = old.ExpiresAt.Add(time.Hour)
	calls := 0
	pinned := pinnedRecoveryToken2228(func() ReconciliationFence {
		calls++
		time.Sleep(60 * time.Millisecond)
		return renewed
	}, old)
	if got := pinned(); got.Generation != 0 || calls != 1 {
		t.Fatalf("late provider renewal revived lease: %+v calls=%d", got, calls)
	}
	if got := pinned(); got.Generation != 0 || calls != 1 {
		t.Fatalf("late provider authority resurrected: %+v calls=%d", got, calls)
	}
}
