package faucet

import (
	"context"
	"errors"
	"net"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// ClaimStageObservation is deliberately limited to fixed stage names, timing,
// and safe status categories. No request values or provider error strings are
// sent to HTTP logging. The observer is optional and cannot affect a claim.
type ClaimStageObservation struct {
	Stage      string
	Outcome    string
	DurationMS int64
}

type claimStageObserverKey6488 struct{}

// WithClaimStageObserver adds read-only diagnostics to the calling context.
// This neither authorizes a claim nor changes transaction/cancellation rules.
func WithClaimStageObserver(ctx context.Context, observer func(ClaimStageObservation)) context.Context {
	if observer == nil {
		return ctx
	}
	return context.WithValue(ctx, claimStageObserverKey6488{}, observer)
}

func observeClaimStage6488(ctx context.Context, stage string, started time.Time, err error) {
	observer, ok := ctx.Value(claimStageObserverKey6488{}).(func(ClaimStageObservation))
	if !ok || observer == nil {
		return
	}
	outcome := "ok"
	var networkTimeout net.Error
	switch {
	case errors.Is(err, domain.ErrNotFound):
		outcome = "not_found"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(ctx.Err(), context.DeadlineExceeded):
		outcome = "deadline"
	case errors.Is(err, context.Canceled), errors.Is(ctx.Err(), context.Canceled):
		outcome = "canceled"
	case errors.As(err, &networkTimeout) && networkTimeout.Timeout():
		outcome = "timeout"
	case err != nil:
		outcome = "error"
	}
	ms := time.Since(started).Milliseconds()
	if ms < 0 {
		ms = 0
	}
	observer(ClaimStageObservation{Stage: stage, Outcome: outcome, DurationMS: ms})
}
