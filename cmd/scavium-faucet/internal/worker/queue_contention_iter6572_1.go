package worker

import (
	"context"
	"errors"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// This private error is constructed only at a known queue boundary where no
// claim escaped and the SQLite store positively witnessed rollback/no BEGIN.
// A joined, wrapped or differently staged error is never a deferral.
type queuePollDeferred6572_1 struct{ busy *domain.QueueContention6572_1 }

func (e *queuePollDeferred6572_1) Error() string { return e.busy.Error() }
func (e *queuePollDeferred6572_1) Unwrap() error { return e.busy }

func deferQueuePoll6572_1(ctx context.Context, err error, stage string) error {
	busy, ok := err.(*domain.QueueContention6572_1)
	if !ok || busy == nil || busy.Stage() != stage {
		return nil
	}
	if cancelErr := ctx.Err(); cancelErr != nil {
		return cancelErr // proven rollback, never an ambiguous shutdown
	}
	return &queuePollDeferred6572_1{busy: busy}
}

// Preserve the historical healthy-fence deferral, but never let a joined
// cleanup/corruption failure hide behind the fence sentinel.
func pureQueueFence6572_1(err error) bool {
	for err != nil {
		if err == domain.ErrReconciliationFenceActive {
			return true
		}
		if _, joined := err.(interface{ Unwrap() []error }); joined {
			return false
		}
		err = errors.Unwrap(err)
	}
	return false
}
