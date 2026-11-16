package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestBackgroundFailureStopsApplication471(t *testing.T) {
	for _, tc := range []struct {
		name string
		run  func(context.Context) error
		want string
	}{
		{"error", func(context.Context) error { return errors.New("lost fence") }, "lost fence"},
		{"unexpected-nil", func(context.Context) error { return nil }, "exited unexpectedly"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			a := &App{ctx: ctx, cancel: cancel, backgroundErrors: make(chan error, 1)}
			a.start("worker", tc.run)
			select {
			case err := <-a.BackgroundErrors():
				if !strings.Contains(err.Error(), "worker stopped") || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("unexpected error: %v", err)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("missing terminal failure")
			}
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
				t.Fatal("background failure did not cancel application")
			}
			a.wg.Wait()
		})
	}
}

func TestBackgroundNormalCancellationDoesNotReportFailure471(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	a := &App{ctx: ctx, cancel: cancel, backgroundErrors: make(chan error, 1)}
	started := make(chan struct{})
	a.start("watcher", func(ctx context.Context) error { close(started); <-ctx.Done(); return ctx.Err() })
	<-started
	cancel()
	a.wg.Wait()
	select {
	case err := <-a.BackgroundErrors():
		t.Fatalf("normal cancellation reported as failure: %v", err)
	default:
	}
}
