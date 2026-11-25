package sqlite

import "context"

// Iter2447-2448: deterministic, opt-in test checkpoints; production callers
// never provide these private context keys.
type releasePrecommitCheckpointKey2447 struct{}
type enqueuePrecommitCheckpointKey2448 struct{}

func releasePrecommitCheckpoint2447(ctx context.Context) {
	if fn, ok := ctx.Value(releasePrecommitCheckpointKey2447{}).(func()); ok && fn != nil {
		fn()
	}
}
func enqueuePrecommitCheckpoint2448(ctx context.Context) {
	if fn, ok := ctx.Value(enqueuePrecommitCheckpointKey2448{}).(func()); ok && fn != nil {
		fn()
	}
}
