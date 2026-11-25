package chain

import (
	"context"
	"errors"
	"testing"
	"time"
)

// cancellationAtHandoff2405 models cancellation in the narrow interval
// between successful chain-ID validation and transfer of the RPC connection.
// No network, goroutine or scheduler race is required to reproduce it.
type cancellationAtHandoff2405 struct {
	context.Context
	checks int
}

func (c *cancellationAtHandoff2405) Err() error {
	c.checks++
	if c.checks >= 6 {
		return context.Canceled
	}
	return nil
}
func (c *cancellationAtHandoff2405) Deadline() (time.Time, bool) { return time.Time{}, false }
func (c *cancellationAtHandoff2405) Done() <-chan struct{}       { return nil }
func (c *cancellationAtHandoff2405) Value(key any) any           { return nil }

func TestRPC2405CancelledAfterValidationClosesSelectedClient(t *testing.T) {
	ctx := &cancellationAtHandoff2405{}
	client := &fakeClient{chainID: 31337}
	calls := 0
	selected, err := newValidatedClient(ctx, "http://primary", []string{"http://secondary"}, 31337, func(context.Context, string) (ClosableChainClient, error) { calls++; return client, nil })
	if !errors.Is(err, context.Canceled) || !client.closed || selected.Client != nil || calls != 1 {
		t.Fatalf("err=%v closed=%v selected=%v calls=%d checks=%d", err, client.closed, selected.Client, calls, ctx.checks)
	}
}
