// Package worker processes queued faucet claims and submits payouts.
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"
)

const (
	postSendPersistenceTimeout = 3 * time.Second
	defaultBatchSize           = 10
	defaultMaxRetries          = 3
	defaultPollInterval        = 5 * time.Second
)

// Config holds tunable parameters for the Worker.
type Config struct {
	// BatchSize is the maximum number of claims processed per poll cycle.
	BatchSize int
	// MaxRetries is the number of send attempts before a claim is dead-lettered.
	MaxRetries int
	// PollInterval controls how often the worker wakes up to look for work.
	PollInterval time.Duration
}

// DefaultConfig returns a Config with conservative production defaults.
func DefaultConfig() Config {
	return Config{
		BatchSize:    defaultBatchSize,
		MaxRetries:   defaultMaxRetries,
		PollInterval: defaultPollInterval,
	}
}

// Worker polls a QueueStore for queued claims, attempts to send them via
// Sender, and acknowledges or retries/dead-letters based on the result.
// It shuts down cleanly when the supplied context is cancelled.
type Worker struct {
	queue   domain.QueueStore
	sender  domain.Sender
	cfg     Config
	log     *slog.Logger
	metrics *observability.RuntimeMetrics
}

// New creates a Worker.  If log is nil, slog.Default() is used.
func New(queue domain.QueueStore, sender domain.Sender, cfg Config, log *slog.Logger) *Worker {
	return NewWithMetrics(queue, sender, cfg, log, nil)
}

// NewWithMetrics creates a Worker with optional runtime metrics instrumentation.
func NewWithMetrics(queue domain.QueueStore, sender domain.Sender, cfg Config, log *slog.Logger, metrics *observability.RuntimeMetrics) *Worker {
	if log == nil {
		log = slog.Default()
	}
	return &Worker{queue: queue, sender: sender, cfg: cfg, log: log, metrics: metrics}
}

// Run blocks until ctx is cancelled.  It processes one batch per PollInterval
// tick and returns nil on clean shutdown.
func (w *Worker) Run(ctx context.Context) error {
	if err := w.validateConfig(); err != nil {
		return err
	}
	ticker := time.NewTicker(w.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := w.processBatch(ctx); err != nil {
				// Persistence failures and ambiguous broadcasts must not be
				// silently retried on the next tick. In particular, a sender
				// blocked after an uncertain broadcast would otherwise cause
				// unrelated claims to be marked failed on subsequent ticks.
				// Only an unwrapped context cancellation is a clean shutdown.
				// Persistence/cleanup errors must remain visible even if the
				// parent context was cancelled during an in-flight send.
				if ctx.Err() != nil && err == ctx.Err() {
					return nil
				}
				w.log.Error("worker: stopping after batch error", "error", err)
				return fmt.Errorf("worker batch stopped: %w", err)
			}
		}
	}
}

// validateConfig rejects invalid runtime configuration instead of allowing a
// zero/negative ticker interval to panic or a zero batch to silently stall.
func (w *Worker) validateConfig() error {
	if w.queue == nil {
		return fmt.Errorf("worker queue is required")
	}
	if w.sender == nil {
		return fmt.Errorf("worker sender is required")
	}
	if w.cfg.PollInterval <= 0 {
		return fmt.Errorf("worker poll interval must be positive")
	}
	if w.cfg.BatchSize <= 0 {
		return fmt.Errorf("worker batch size must be positive")
	}
	if w.cfg.MaxRetries <= 0 {
		return fmt.Errorf("worker max retries must be positive")
	}
	return nil
}

// processBatch dequeues up to BatchSize claims and processes each one.
func (w *Worker) processBatch(ctx context.Context) error {
	if err := w.validateConfig(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Optional durable recovery: a crash or queue error after claim commit
	// must not strand a received claim forever. SQLite performs a bounded,
	// conditional transition and never requeues sending/terminal claims.
	if recoverer, ok := w.queue.(interface {
		RecoverReceivedClaims(context.Context, int) (int, error)
	}); ok {
		if _, err := recoverer.RecoverReceivedClaims(ctx, w.cfg.BatchSize); err != nil {
			// Recovery implementations may serialize received->queued repair
			// against operator reconciliation. Treat a healthy lease as
			// temporary contention, just like payout reservation below.
			if errors.Is(err, domain.ErrReconciliationFenceActive) {
				w.log.Debug("worker: received-claim recovery deferred for reconciliation")
				return nil
			}
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return err
		}
	}
	// Reserve only the claim we are about to send. Reserving a whole batch
	// would strand the unprocessed claims in `sending` if an Ack/Fail write
	// fails, or if shutdown occurs between sends. Keep BatchSize as the
	// maximum number of successful reservations per poll cycle.
	for processed := 0; processed < w.cfg.BatchSize; processed++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		// Prefer the atomic, single-inflight reservation supported by SQLite.
		// Other queue implementations retain their existing interface.
		var claims []domain.Claim
		var err error
		if exclusive, ok := w.queue.(interface {
			DequeueOneForPayout(context.Context) ([]domain.Claim, error)
		}); ok {
			claims, err = exclusive.DequeueOneForPayout(ctx)
		} else {
			claims, err = w.queue.DequeueBatch(ctx, 1)
		}
		if err != nil {
			// A healthy reconciliation lease is expected temporary contention.
			// Stop this poll without stopping the worker or marking a claim failed.
			// Corrupt fences and other database errors remain fatal.
			if errors.Is(err, domain.ErrReconciliationFenceActive) {
				w.log.Debug("worker: payout reservation deferred for reconciliation")
				return nil
			}
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return err
		}
		if len(claims) == 0 {
			break
		}
		if len(claims) != 1 {
			return fmt.Errorf("worker queue returned %d claims for a single reservation", len(claims))
		}
		if w.metrics != nil {
			w.metrics.IncQueueDequeued(1)
		}
		claim := claims[0]
		if err := ctx.Err(); err != nil {
			// Reservation succeeded, but no send was attempted. Release only
			// this unsent reservation using a bounded cleanup context; the
			// caller's context is already cancelled.
			releaser, ok := w.queue.(interface {
				ReleaseUnsentClaim(context.Context, string) error
			})
			if !ok {
				return fmt.Errorf("claim %s reserved without a send; queue cannot release: %w", claim.ID, err)
			}
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			releaseErr := releaser.ReleaseUnsentClaim(cleanupCtx, claim.ID)
			cancel()
			if releaseErr != nil {
				return fmt.Errorf("release unsent claim %s after cancellation: %w", claim.ID, releaseErr)
			}
			return err
		}
		tx, sendErr := w.sender.Send(ctx, claim)
		if sendErr != nil {
			if w.metrics != nil {
				w.metrics.IncQueueSendFailed()
			}
			w.log.Warn("worker: send failed", "claim_id", claim.ID, "error", sendErr)
			// A broadcast RPC failure does not prove that the network rejected
			// the signed transaction. Leave the claim in `sending` for manual
			// or future hash-based reconciliation; never enqueue another payout.
			if chain.IsBroadcastUncertain(sendErr) || chain.IsSenderBlocked(sendErr) ||
				errors.Is(sendErr, context.Canceled) || errors.Is(sendErr, context.DeadlineExceeded) {
				// A timeout or cancellation returned by the sender does not
				// establish whether the signed transaction reached the network.
				// Do not call Fail: that could requeue and duplicate a payout.
				return fmt.Errorf("claim %s requires on-chain reconciliation: %w", claim.ID, sendErr)
			}
			// The sender has already returned. Persist the outcome even when
			// shutdown cancelled the request context. Never start another send.
			persistCtx, persistCancel := context.WithTimeout(context.WithoutCancel(ctx), postSendPersistenceTimeout)
			failErr := w.queue.Fail(persistCtx, claim.ID, sendErr.Error(), w.cfg.MaxRetries)
			persistCancel()
			if failErr != nil {
				w.log.Error("worker: fail claim", "claim_id", claim.ID, "error", failErr)
				return fmt.Errorf("persist failure for claim %s: %w", claim.ID, failErr)
			}
			continue
		}
		// A successful RPC send must be acknowledged even if shutdown
		// cancelled ctx while the RPC was in flight. Bound this cleanup.
		persistCtx, persistCancel := context.WithTimeout(context.WithoutCancel(ctx), postSendPersistenceTimeout)
		ackErr := w.queue.Ack(persistCtx, claim.ID, tx)
		persistCancel()
		if ackErr != nil {
			if w.metrics != nil {
				w.metrics.IncQueueAckFailed()
			}
			w.log.Error("worker: ack claim", "claim_id", claim.ID, "error", ackErr)
			return fmt.Errorf("persist acknowledgement for claim %s: %w", claim.ID, ackErr)
		}
		if w.metrics != nil {
			w.metrics.IncQueueSendSucceeded()
		}
	}
	return nil
}
