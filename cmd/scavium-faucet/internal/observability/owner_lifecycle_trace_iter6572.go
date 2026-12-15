package observability

import (
	"context"
	"sync/atomic"
	"time"
)

// Only counters are attached to a request. No owner, credential, RPC URL or
// request body is retained by this diagnostic context.
type lifecycleTraceKey6572 struct{}
type LifecycleRPCTrace6572 struct{ calls, nanos atomic.Int64 }

func WithLifecycleRPCTrace6572(ctx context.Context) (context.Context, *LifecycleRPCTrace6572) {
	t := &LifecycleRPCTrace6572{}
	return context.WithValue(ctx, lifecycleTraceKey6572{}, t), t
}
func ObserveLifecycleRPC6572(ctx context.Context) func() {
	if ctx != nil {
		if t, ok := ctx.Value(lifecycleTraceKey6572{}).(*LifecycleRPCTrace6572); ok {
			started := time.Now()
			t.calls.Add(1)
			return func() { t.nanos.Add(time.Since(started).Nanoseconds()) }
		}
	}
	return func() {}
}
func (t *LifecycleRPCTrace6572) Counts() (int64, int64) {
	return t.calls.Load(), t.nanos.Load() / int64(time.Millisecond)
}
