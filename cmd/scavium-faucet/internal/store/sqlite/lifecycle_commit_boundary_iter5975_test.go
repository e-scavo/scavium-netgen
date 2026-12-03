package sqlite

import (
	"context"
	"testing"
)

// Once a synchronous lifecycle write returns confirmed success, cancellation
// observed immediately afterward must not turn that commit into a false error.
func TestLifecycle5975CommittedWriteNotReportedAsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	err := retryBusyLifecycle5963(ctx, func() error {
		calls++
		cancel() // models cancellation just after a successful durable commit
		return nil
	})
	if err != nil || calls != 1 {
		t.Fatalf("confirmed commit got err=%v calls=%d", err, calls)
	}
}
