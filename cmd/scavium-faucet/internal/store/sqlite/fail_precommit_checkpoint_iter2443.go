package sqlite

import "context"

// Iter2443: an opt-in deterministic checkpoint for tests of the precise
// release-before-commit boundary. Production callers never install this key.
type failPrecommitCheckpointKey2443 struct{}

func failPrecommitCheckpoint2443(ctx context.Context) {
	if callback, ok := ctx.Value(failPrecommitCheckpointKey2443{}).(func()); ok && callback != nil {
		callback()
	}
}
