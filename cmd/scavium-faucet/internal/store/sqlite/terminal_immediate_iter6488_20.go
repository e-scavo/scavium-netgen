package sqlite

import "context"

// A private deterministic test seam after the first sent transaction read.
// Production callers never set this context key; it has no effect on payout
// authorization, receipt checks, fencing or terminal SQL writes.
type terminalReadCheckpointKey6488_20 struct{}

func terminalReadCheckpoint6488_20(ctx context.Context) {
	if f, ok := ctx.Value(terminalReadCheckpointKey6488_20{}).(func()); ok {
		f()
	}
}
