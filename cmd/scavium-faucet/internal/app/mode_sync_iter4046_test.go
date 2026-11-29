package app

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestApp4046ModeSyncRejectsInvalidInterval(t *testing.T) {
	if err := runAuditedModeSync4045(context.Background(), nil, 0); err == nil {
		t.Fatal("expected invalid interval")
	}
}

func TestApp4046ModeSyncCancelledBeforeTick(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := runAuditedModeSync4045(ctx, nil, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
