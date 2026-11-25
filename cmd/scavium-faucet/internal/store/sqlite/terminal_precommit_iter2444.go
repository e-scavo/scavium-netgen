package sqlite

import "context"

// terminalPrecommitCheckpointKey2444 is an unexported, test-only seam. It is
// never populated by production callers; no external package can forge it.
type terminalPrecommitCheckpointKey2444 struct{}

func terminalPrecommitCheckpoint2444(ctx context.Context) {
	if callback, ok := ctx.Value(terminalPrecommitCheckpointKey2444{}).(func()); ok && callback != nil {
		callback()
	}
}
