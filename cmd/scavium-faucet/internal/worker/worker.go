// Package worker processes queued faucet claims and submits payouts.
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"

	"github.com/ethereum/go-ethereum/common"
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
	queue                       domain.QueueStore
	sender                      domain.Sender
	cfg                         Config
	log                         *slog.Logger
	metrics                     *observability.RuntimeMetrics
	confirmedRecovery           func(context.Context) error
	confirmedRecoveryConfigured bool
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

// WithConfirmedRecovery422 explicitly enables a read-only-broadcast recovery pass
// before each payout poll. The callback must only reconcile confirmed signed
// attempts with durable canonical evidence and must enforce its own fencing.
// No recovery is configured by default. A failure stops the worker fail-closed.
// Configure this before Run; do not mutate a running Worker.
func (w *Worker) WithConfirmedRecovery422(reconcile func(context.Context) error) *Worker {
	if w == nil {
		return nil
	}
	w.confirmedRecovery = reconcile
	w.confirmedRecoveryConfigured = true
	return w
}

// Run blocks until ctx is cancelled.  It processes one batch per PollInterval
// tick and returns nil on clean shutdown.
func (w *Worker) Run(ctx context.Context) error {
	if ctx == nil {
		return errors.New("worker run requires context")
	}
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

// nilWorkerDependency490 detects typed-nil interface implementations before
// calling their methods. A typed-nil queue or sender must fail at startup,
// rather than panic after a claim has already been reserved.
func nilWorkerDependency490(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}

// validateConfig rejects invalid runtime configuration instead of allowing a
// zero/negative ticker interval to panic or a zero batch to silently stall.
func (w *Worker) validateConfig() error {
	if w == nil {
		return errors.New("worker is required")
	}
	if nilWorkerDependency490(w.queue) {
		return fmt.Errorf("worker queue is required")
	}
	if nilWorkerDependency490(w.sender) {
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
	if ctx == nil {
		return errors.New("worker batch requires context")
	}
	if err := w.validateConfig(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Explicitly opted-in canonical recovery runs before any new reservation.
	// A failure must not be hidden as healthy lease contention: an ambiguous
	// outcome or lost fence must stop this worker before another payout.
	if w.confirmedRecoveryConfigured {
		if w.confirmedRecovery == nil {
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return errors.New("confirmed signed recovery preflight explicitly configured without callback")
		}
		if err := w.confirmedRecovery(ctx); err != nil {
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return joinWorkerCancellation1934(ctx, fmt.Errorf("confirmed signed recovery preflight: %w", err))
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	// Optional durable recovery: a crash or queue error after claim commit
	// must not strand a received claim forever. SQLite performs a bounded,
	// conditional transition and never requeues sending/terminal claims.
	if recoverer, ok := w.queue.(interface {
		RecoverReceivedClaims(context.Context, int) (int, error)
	}); ok {
		recovered, err := recoverer.RecoverReceivedClaims(ctx, w.cfg.BatchSize)
		if err != nil {
			// Recovery implementations may serialize received->queued repair
			// against operator reconciliation. Treat a healthy lease as
			// temporary contention, just like payout reservation below.
			if errors.Is(err, domain.ErrReconciliationFenceActive) {
				// Iter1555: a canceled recovery is not healthy lease contention.
				// Never report a canceled batch as a successful deferral.
				if cancelErr := ctx.Err(); cancelErr != nil {
					return cancelErr
				}
				w.log.Debug("worker: received-claim recovery deferred for reconciliation")
				return nil
			}
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return joinWorkerCancellation1934(ctx, err)
		}
		// A recovery implementation must not report an impossible count.
		// Treat a broken queue contract as fatal before reserving a payout.
		if recovered < 0 || recovered > w.cfg.BatchSize {
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return joinWorkerCancellation1934(ctx, fmt.Errorf("received-claim recovery returned invalid count %d (limit %d)", recovered, w.cfg.BatchSize))
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		// Iter484: received->queued is a state mutation between the initial
		// canonical preflight and the first payout reservation. Revalidate
		// after a nonempty recovery, never inheriting a stale authorization.
		if recovered > 0 && w.confirmedRecoveryConfigured {
			if err := w.confirmedRecovery(ctx); err != nil {
				if w.metrics != nil {
					w.metrics.IncWorkerBatchFailed()
				}
				return joinWorkerCancellation1934(ctx, fmt.Errorf("confirmed signed recovery after received-claim repair: %w", err))
			}
			if err := ctx.Err(); err != nil {
				return err
			}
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
		// Iter478: a batch can contain several independent payout reservations.
		// The first preflight only authorizes the first reservation; after an
		// on-chain send/ack, inspect canonical evidence again before reserving
		// the next claim. Never let a prior clean preflight authorize a later
		// payout after the chain or journal has changed.
		if processed > 0 && w.confirmedRecoveryConfigured {
			if err := w.confirmedRecovery(ctx); err != nil {
				if w.metrics != nil {
					w.metrics.IncWorkerBatchFailed()
				}
				return joinWorkerCancellation1934(ctx, fmt.Errorf("confirmed signed recovery before subsequent reservation: %w", err))
			}
			if err := ctx.Err(); err != nil {
				return err
			}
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
		if err != nil && len(claims) > 0 {
			// Iter1586: a broken reservation adapter may return a durable
			// reservation together with an error. Never discard the returned
			// identities: the claims could remain stuck in sending forever.
			// Do not invoke the sender, even when the error resembles a healthy
			// reconciliation fence. Preserve both the original error and every
			// cleanup failure for operator reconciliation.
			failures := []error{fmt.Errorf("payout reservation returned claims together with error: %w", err)}
			// Iter1589: cancellation can race with an adapter error after a
			// durable reservation. Preserve both causes so callers do not lose
			// shutdown semantics while the unsent leases are being released.
			if cancelErr := ctx.Err(); cancelErr != nil && !errors.Is(err, cancelErr) {
				failures = append(failures, cancelErr)
			}
			seen := make(map[string]struct{}, len(claims))
			for _, reserved := range claims {
				if _, duplicate := seen[reserved.ID]; duplicate {
					continue
				}
				seen[reserved.ID] = struct{}{}
				if releaseErr := w.releaseCanceledReservation(ctx, reserved.ID, err); releaseErr != nil && releaseErr != err {
					// releaseCanceledReservation returns the cause on success.
					// Only append a distinct cleanup failure.
					failures = append(failures, releaseErr)
				}
			}
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return joinWorkerCancellation1934(ctx, errors.Join(failures...))
		}
		if err != nil {
			// A healthy reconciliation lease is expected temporary contention.
			// Stop this poll without stopping the worker or marking a claim failed.
			// Corrupt fences and other database errors remain fatal.
			if errors.Is(err, domain.ErrReconciliationFenceActive) {
				// Iter1557: a reservation adapter may return a healthy fence
				// after cancellation. A canceled poll is not a normal deferral.
				if cancelErr := ctx.Err(); cancelErr != nil {
					return cancelErr
				}
				w.log.Debug("worker: payout reservation deferred for reconciliation")
				return nil
			}
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return joinWorkerCancellation1934(ctx, err)
		}
		if len(claims) == 0 {
			// Iter1558: a canceled dequeue must not report an idle batch.
			if cancelErr := ctx.Err(); cancelErr != nil {
				return cancelErr
			}
			break
		}
		if len(claims) != 1 {
			// Iter1563: an adapter can violate the single-reservation contract
			// without canceling the request. A durable reservation may already
			// exist; attempt to release every identifiable unsent claim before
			// failing closed. Never send any member of a malformed batch.
			contractErr := fmt.Errorf("worker queue returned %d claims for a single reservation", len(claims))
			cancelErr := ctx.Err()
			var failures []error
			failures = append(failures, contractErr)
			if cancelErr != nil {
				failures = append(failures, cancelErr)
			}
			// Iter1566: a broken adapter can repeat the same durable lease in
			// its response. Releasing the same ID twice may make a successful
			// cleanup appear to have failed (or race a new reservation).
			// Deduplicate cleanup by durable identity, not by list position.
			seen := make(map[string]struct{}, len(claims))
			for _, reserved := range claims {
				if _, duplicate := seen[reserved.ID]; duplicate {
					continue
				}
				seen[reserved.ID] = struct{}{}
				if err := w.releaseCanceledReservation(ctx, reserved.ID, contractErr); err != nil && err != contractErr {
					failures = append(failures, err)
				}
			}
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return joinWorkerCancellation1934(ctx, errors.Join(failures...))
		}
		// Iter1559: a reservation adapter may cancel after persisting the lease.
		// Release it before inspecting untrusted claim metadata, otherwise a
		// malformed claim can strand a reserved payout on shutdown.
		if cancelErr := ctx.Err(); cancelErr != nil && len(claims) == 1 {
			return w.releaseCanceledReservation(ctx, claims[0].ID, cancelErr)
		}
		if w.metrics != nil {
			w.metrics.IncQueueDequeued(1)
		}
		claim := claims[0]
		// Iter491: an untrusted queue must not pass an incomplete or
		// economically invalid reservation to an arbitrary sender. A bad
		// reservation is retained for investigation; never call Fail here,
		// because a stale/corrupt queue may have durable signed evidence.
		// Iter496: a reservation carrying an existing transaction is not a new
		// payout authorization. Preserve the claim for operator inspection.
		// Iter497: reject ERC20 decimals outside the EVM uint8 metadata range.
		if claim.Transaction != nil || (claim.TokenType == domain.TokenTypeERC20 &&
			(claim.TokenDecimals < 0 || claim.TokenDecimals > 255)) {
			return fmt.Errorf("unsafe reserved payout claim: existing transaction or invalid ERC20 metadata")
		}
		if claim.ID == "" || claim.Address == (common.Address{}) ||
			claim.AmountWei == nil || claim.AmountWei.Sign() <= 0 || claim.AmountWei.BitLen() > 256 ||
			(claim.TokenType != "" && claim.TokenType != domain.TokenTypeNative && claim.TokenType != domain.TokenTypeERC20) ||
			(claim.TokenType == domain.TokenTypeERC20 && claim.TokenAddress == (common.Address{})) {
			return fmt.Errorf("unsafe reserved payout claim: invalid identity, recipient or amount")
		}
		if err := ctx.Err(); err != nil {
			return w.releaseCanceledReservation(ctx, claim.ID, err)
		}
		tx, sendErr := w.sender.Send(ctx, claim)
		if sendErr != nil {
			if w.metrics != nil {
				w.metrics.IncQueueSendFailed()
			}
			w.log.Warn("worker: send failed", "claim_id", claim.ID, "error", sendErr)
			// Iter493: in production recovery mode, a generic sender error is NOT
			// proof of pre-broadcast rejection. Only a separate, verified
			// pre-submission protocol could safely authorize Fail/requeue.
			// A broadcast RPC failure does not prove that the network rejected
			// the signed transaction. Leave the claim in `sending` for manual
			// or future hash-based reconciliation; never enqueue another payout.
			if w.confirmedRecoveryConfigured || tx.Hash != (common.Hash{}) || ctx.Err() != nil ||
				chain.IsBroadcastUncertain(sendErr) || chain.IsSenderBlocked(sendErr) ||
				errors.Is(sendErr, context.Canceled) || errors.Is(sendErr, context.DeadlineExceeded) {
				// A timeout or cancellation returned by the sender does not
				// establish whether the signed transaction reached the network.
				// Do not call Fail: that could requeue and duplicate a payout.
				// Iter1593: cancellation can arrive after the sender has returned
				// an unrelated RPC error. Retain both causes while preserving the
				// reserved claim for reconciliation; never requeue it.
				if cancelErr := ctx.Err(); cancelErr != nil && !errors.Is(sendErr, cancelErr) {
					return errors.Join(fmt.Errorf("claim %s requires on-chain reconciliation: %w", claim.ID, sendErr), cancelErr)
				}
				return fmt.Errorf("claim %s requires on-chain reconciliation: %w", claim.ID, sendErr)
			}
			// The sender has already returned. Persist the outcome even when
			// shutdown cancelled the request context. Never start another send.
			persistCtx, persistCancel := context.WithTimeout(context.WithoutCancel(ctx), postSendPersistenceTimeout)
			failErr := w.queue.Fail(persistCtx, claim.ID, sendErr.Error(), w.cfg.MaxRetries)
			persistCancel()
			if failErr != nil {
				w.log.Error("worker: fail claim", "claim_id", claim.ID, "error", failErr)
				// Iter1592: both the sender failure and the failed durable
				// transition matter for diagnosis and retry safety. Do not
				// discard the originating RPC failure when persistence fails.
				// Iter1933: persistence may cancel the parent after reporting its
				// own failure. Keep shutdown, send and write errors together.
				causes := []error{fmt.Errorf("send claim %s: %w", claim.ID, sendErr),
					fmt.Errorf("persist failure for claim %s: %w", claim.ID, failErr)}
				if cancelErr := ctx.Err(); cancelErr != nil && !errors.Is(sendErr, cancelErr) && !errors.Is(failErr, cancelErr) {
					causes = append(causes, cancelErr)
				}
				return errors.Join(causes...)
			}
			// Iter1931: a queue may cancel the parent immediately after its
			// successful durable Fail transition. Even when this was the final
			// reservation, propagate shutdown instead of reporting a healthy poll.
			// The already persisted retry/dead-letter decision must not be undone.
			if cancelErr := ctx.Err(); cancelErr != nil {
				return cancelErr
			}
			continue
		}
		// Iter494: production recovery requires a durable transaction identity.
		// A sender returning success without a hash cannot be safely
		// acknowledged as an on-chain payout. Preserve sending for review.
		if w.confirmedRecoveryConfigured && tx.Hash == (common.Hash{}) {
			return fmt.Errorf("claim %s: sender reported success without a transaction hash; reconciliation required", claim.ID)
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
			// Iter1594: a shutdown can race with a successful send and a
			// failed acknowledgement. Preserve the canceled lifecycle and
			// the durable write failure without treating the payout as unsent.
			if cancelErr := ctx.Err(); cancelErr != nil && !errors.Is(ackErr, cancelErr) {
				return errors.Join(fmt.Errorf("persist acknowledgement for claim %s: %w", claim.ID, ackErr), cancelErr)
			}
			return fmt.Errorf("persist acknowledgement for claim %s: %w", claim.ID, ackErr)
		}
		if w.metrics != nil {
			w.metrics.IncQueueSendSucceeded()
		}
		// Iter1929: Ack is already durable. Cancellation after Ack must be
		// reported even when this was the last claim in the batch. Never
		// release/requeue the already sent payout.
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	// Iter1932: cancellation may arrive between the last successful queue
	// operation and the end of a poll. Never return a successful batch when
	// the caller has already canceled it.
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}

// joinWorkerCancellation1934 preserves a storage/recovery failure and a
// concurrently canceled lifecycle as distinct causes. Neither the durable
// failure nor shutdown may be hidden by whichever happened to return last.
// The helper does not turn an adapter failure into a healthy shutdown.
func joinWorkerCancellation1934(ctx context.Context, cause error) error {
	if cause == nil || ctx == nil {
		return cause
	}
	if cancelErr := ctx.Err(); cancelErr != nil && !errors.Is(cause, cancelErr) {
		return errors.Join(cause, cancelErr)
	}
	return cause
}

// releaseCanceledReservation uses a fresh bounded cleanup context because the
// caller's canceled context cannot reliably release a persisted lease. Never
// send a payout when a reservation was canceled before sender invocation.
func (w *Worker) releaseCanceledReservation(ctx context.Context, id string, cancelErr error) error {
	if id == "" {
		return joinWorkerCancellation1934(ctx, fmt.Errorf("canceled reservation has no claim ID; cannot release safely: %w", cancelErr))
	}
	releaser, ok := w.queue.(interface {
		ReleaseUnsentClaim(context.Context, string) error
	})
	if !ok {
		return joinWorkerCancellation1934(ctx, fmt.Errorf("claim %s reserved without a send; queue cannot release: %w", id, cancelErr))
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	releaseErr := releaser.ReleaseUnsentClaim(cleanupCtx, id)
	cancel()
	if releaseErr != nil {
		return joinWorkerCancellation1934(ctx, errors.Join(cancelErr, fmt.Errorf("release unsent claim %s after cancellation: %w", id, releaseErr)))
	}
	return joinWorkerCancellation1934(ctx, cancelErr)
}
