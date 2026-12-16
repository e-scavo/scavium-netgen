// Package worker processes queued faucet claims and submits payouts.
package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"reflect"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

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
	postReservationGuard6488_17 func(context.Context, domain.Claim) error
	canonicalAudit              func(context.Context) error
	canonicalAuditConfigured    bool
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

// WithPostReservationGuard6488_17 configures the narrow pre-broadcast guard
// for a newly reserved claim. The general recovery preflight still runs before
// dequeue and between claims; it must never mistake this worker's own fresh
// unsigned reservation for an orphaned payout from a previous process.
// Configure this only with a fenced, fail-closed store implementation.
func (w *Worker) WithPostReservationGuard6488_17(guard func(context.Context, domain.Claim) error) *Worker {
	if w == nil {
		return nil
	}
	w.postReservationGuard6488_17 = guard
	return w
}

// WithCanonicalAudit2944 opts in to a bounded, durable canonical audit cycle
// before each payout poll. The callback must never mutate payment state or
// broadcast transactions. Failures stop the worker before reserving a claim:
// an incomplete audit must not silently appear healthy. Configure before Run.
// The caller must supply the SQLite audit-cycle callback and RPC dependency;
// no automatic RPC wiring is implied by this worker-level integration.
func (w *Worker) WithCanonicalAudit2944(audit func(context.Context) error) *Worker {
	if w == nil {
		return nil
	}
	w.canonicalAudit = audit
	w.canonicalAuditConfigured = true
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
	consecutiveQueueBusy := 0

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := w.processBatch(ctx); err != nil {
				// Only processBatch's two explicit pre-reservation branches
				// can issue this private deferral witness. Do not inspect a
				// generic error chain for SQLite codes: Send/ACK and fence
				// cleanup can have ambiguous economic outcomes.
				if deferred, ok := err.(*queuePollDeferred6572_1); ok {
					if ctx.Err() != nil {
						return nil // rollback already proven; no escaped reservation
					}
					consecutiveQueueBusy++
					if consecutiveQueueBusy <= 2 {
						w.log.Warn("worker: transient sqlite queue contention; deferring fresh poll",
							"stage", deferred.busy.Stage(), "sqlite_code", deferred.busy.Code(),
							"busy_poll", consecutiveQueueBusy, "max_deferred_polls", 2)
						// Reset instead of consuming a tick accumulated during
						// busy_timeout. One full poll interval is our backoff.
						ticker.Reset(w.cfg.PollInterval)
						continue
					}
				}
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
			consecutiveQueueBusy = 0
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
	// The opt-in canonical monitor runs before any new payout reservation.
	// It is observational only; never reopens a previously confirmed claim.
	if w.canonicalAuditConfigured {
		if w.canonicalAudit == nil {
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return errors.New("canonical audit explicitly configured without callback")
		}
		if err := w.canonicalAudit(ctx); err != nil {
			if w.metrics != nil {
				w.metrics.IncWorkerBatchFailed()
			}
			return joinWorkerCancellation1934(ctx, fmt.Errorf("canonical audit preflight: %w", err))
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
			if recovered == 0 && pureQueueFence6572_1(err) {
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
			if recovered == 0 {
				if deferred := deferQueuePoll6572_1(ctx, err, domain.QueueRecover6572_1); deferred != nil {
					return deferred
				}
			}
			return joinWorkerCancellation1934(ctx, fmt.Errorf("received-claim recovery: %w", err))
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
		// Iter2968: received-claim repair changes durable queue state after the
		// initial canonical inspection. A successful preflight must not be
		// reused to authorize a new reservation after that mutation.
		if recovered > 0 && w.canonicalAuditConfigured {
			if err := w.canonicalAudit(ctx); err != nil {
				if w.metrics != nil {
					w.metrics.IncWorkerBatchFailed()
				}
				return joinWorkerCancellation1934(ctx, fmt.Errorf("canonical audit after received-claim repair: %w", err))
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
	}
	// Iter2505: a sender adapter must not associate one transaction hash with
	// multiple claims in the same batch. A duplicated hash cannot prove two
	// distinct payouts; stop before persisting the second ACK. SQLite retains
	// the durable cross-batch uniqueness/reconciliation responsibility.
	ackedHashes2505 := make(map[common.Hash]string)
	// Iter2553: a faulty queue adapter must not hand the same durable claim
	// back to this worker twice in one poll. Hash deduplication happens only
	// after Send and is too late to prevent a second network submission.
	seenClaimIDs2553 := make(map[string]struct{})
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
		// Iter2969: every additional reservation requires a fresh canonical
		// inspection. An earlier clean page cannot authorize subsequent payouts
		// after the previous transaction changed chain/journal state.
		if processed > 0 && w.canonicalAuditConfigured {
			if err := w.canonicalAudit(ctx); err != nil {
				if w.metrics != nil {
					w.metrics.IncWorkerBatchFailed()
				}
				return joinWorkerCancellation1934(ctx, fmt.Errorf("canonical audit before subsequent reservation: %w", err))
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
			protected := signedReservationIDsAt3141(claims, time.Now())
			seen := make(map[string]struct{}, len(claims))
			for _, reserved := range claims {
				if _, duplicate := seen[reserved.ID]; duplicate {
					continue
				}
				seen[reserved.ID] = struct{}{}
				// Iter2555: a later malformed/error dequeue may replay a claim
				// already sent in this poll. Releasing that identity would
				// undo or race its durable ACK; keep it for reconciliation.
				// Iter2636: an adapter may expose already-signed evidence in a
				// malformed reservation. Never release a possibly broadcast
				// transaction as if it were an unsent lease.
				if _, hasEvidence := protected[reserved.ID]; hasEvidence {
					// Iter2807: a missing durable identity is not transaction proof.
					// Report the actual invalid identity while preserving the same
					// fail-closed no-release behavior for ambiguous reservations.
					if reserved.ID == "" {
						failures = append(failures, errors.New("malformed reservation has no claim ID; reconciliation required"))
					} else if reserved.Transaction != nil {
						failures = append(failures, fmt.Errorf("claim %s has transaction evidence in malformed reservation; reconciliation required", reserved.ID))
					} else {
						failures = append(failures, fmt.Errorf("claim %s has invalid reservation identity; reconciliation required", reserved.ID))
					}
					continue
				}
				if _, previouslyProcessed := seenClaimIDs2553[reserved.ID]; previouslyProcessed {
					failures = append(failures, fmt.Errorf("claim %s replayed in failed reservation; reconciliation required", reserved.ID))
					continue
				}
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
			if pureQueueFence6572_1(err) {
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
			if deferred := deferQueuePoll6572_1(ctx, err, domain.QueueReserve6572_1); deferred != nil {
				return deferred
			}
			return joinWorkerCancellation1934(ctx, fmt.Errorf("payout reservation: %w", err))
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
			protected := signedReservationIDsAt3141(claims, time.Now())
			seen := make(map[string]struct{}, len(claims))
			for _, reserved := range claims {
				if _, duplicate := seen[reserved.ID]; duplicate {
					continue
				}
				seen[reserved.ID] = struct{}{}
				// Iter2555: never release a prior ACK/Fail identity on a
				// malformed subsequent reservation response.
				// Iter2636: an adapter may expose already-signed evidence in a
				// malformed reservation. Never release a possibly broadcast
				// transaction as if it were an unsent lease.
				if _, hasEvidence := protected[reserved.ID]; hasEvidence {
					// Iter2807: a missing durable identity is not transaction proof.
					// Report the actual invalid identity while preserving the same
					// fail-closed no-release behavior for ambiguous reservations.
					if reserved.ID == "" {
						failures = append(failures, errors.New("malformed reservation has no claim ID; reconciliation required"))
					} else if reserved.Transaction != nil {
						failures = append(failures, fmt.Errorf("claim %s has transaction evidence in malformed reservation; reconciliation required", reserved.ID))
					} else {
						failures = append(failures, fmt.Errorf("claim %s has invalid reservation identity; reconciliation required", reserved.ID))
					}
					continue
				}
				if _, previouslyProcessed := seenClaimIDs2553[reserved.ID]; previouslyProcessed {
					failures = append(failures, fmt.Errorf("claim %s replayed in malformed reservation; reconciliation required", reserved.ID))
					continue
				}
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
			// Iter2648: cancellation must not release an adapter snapshot that
			// is already post-send or terminal. This branch runs before the
			// normal reservation lifecycle guard; preserve the identity for
			// reconciliation rather than reopening it for another worker.
			if !isActiveReservation2650(claims[0].Status) {
				return errors.Join(cancelErr, fmt.Errorf("claim %s has post-send or terminal status %s after canceled reservation; reconciliation required", claims[0].ID, claims[0].Status))
			}
			if _, previouslyProcessed := seenClaimIDs2553[claims[0].ID]; previouslyProcessed {
				return errors.Join(cancelErr, fmt.Errorf("claim %s replayed during canceled reservation; reconciliation required", claims[0].ID))
			}
			if strings.TrimSpace(claims[0].ID) == "" {
				return errors.Join(cancelErr, fmt.Errorf("canceled reservation has no claim ID; cannot release safely; reconciliation required"))
			}
			if claims[0].Transaction != nil {
				return errors.Join(cancelErr, fmt.Errorf("claim %s has transaction evidence after canceled reservation; reconciliation required", claims[0].ID))
			}
			if !validUnsentReservation2652(claims[0]) {
				return errors.Join(cancelErr, fmt.Errorf("claim %s has ambiguous reservation evidence after cancellation; reconciliation required", claims[0].ID))
			}
			return w.releaseCanceledReservation(ctx, claims[0].ID, cancelErr)
		}
		if w.metrics != nil {
			w.metrics.IncQueueDequeued(1)
		}
		claim := claims[0]
		// A repeated reservation is ambiguous: the previous ACK may already
		// be durable, or its outcome may be uncertain. Do not release, Fail,
		// or send this claim again; stop for durable reconciliation.
		if claim.ID != "" {
			if _, repeated := seenClaimIDs2553[claim.ID]; repeated {
				return fmt.Errorf("claim %s reserved twice in one payout batch; reconciliation required", claim.ID)
			}
			seenClaimIDs2553[claim.ID] = struct{}{}
		}
		// Iter491: an untrusted queue must not pass an incomplete or
		// economically invalid reservation to an arbitrary sender. A bad
		// reservation is retained for investigation; never call Fail here,
		// because a stale/corrupt queue may have durable signed evidence.
		// Iter496: a reservation carrying an existing transaction is not a new
		// payout authorization. Preserve the claim for operator inspection.
		// Iter497: reject ERC20 decimals outside the EVM uint8 metadata range.
		// Iter2647: a broken reservation adapter must never authorize a new
		// broadcast for a claim already in a post-send or terminal lifecycle.
		// Queue implementations may return queued or sending snapshots for
		// compatibility, but sent/confirmed/failed/rejected are not payout
		// reservations. Preserve the lease for durable reconciliation.
		if !isActiveReservation2650(claim.Status) {
			return fmt.Errorf("unsafe reserved payout claim %s: terminal or post-send status %s; reconciliation required", claim.ID, claim.Status)
		}
		if claim.Transaction != nil || (claim.TokenType == domain.TokenTypeERC20 &&
			(claim.TokenDecimals < 0 || claim.TokenDecimals > 255)) {
			return fmt.Errorf("unsafe reserved payout claim: existing transaction or invalid ERC20 metadata")
		}
		// Iter2634: reject whitespace-only claim identities before Send. Such an
		// identity is not addressable for a durable ACK/recovery lookup and must
		// never reach a network broadcaster. Preserve the reserved state for
		// investigation rather than calling Fail/requeue on ambiguous storage.
		// Iter2655: share the same economic-identity invariant with malformed
		// cleanup. Otherwise a native claim carrying ERC20 metadata could be
		// rejected for release yet still be broadcast through the normal path.
		if !validUnsentReservation2652(claim) {
			return fmt.Errorf("unsafe reserved payout claim: invalid identity, recipient or amount")
		}
		if err := ctx.Err(); err != nil {
			return w.releaseCanceledReservation(ctx, claim.ID, err)
		}
		// Iter2642: the canonical preflight before Dequeue does not authorize
		// broadcasting indefinitely. Another process can change the durable
		// signed-attempt journal while this worker is reserving the claim.
		// Revalidate after reservation and immediately before Send. If the
		// inspection fails, retain the reserved claim for reconciliation: it
		// is unsafe to release or requeue an ambiguous payout automatically.
		if w.confirmedRecoveryConfigured {
			// Iter6488.17: the general startup preflight rejects *all* unsigned
			// sending rows, including the one Dequeue just created. Use the
			// narrowly scoped, fenced post-reservation gate in production.
			// Legacy/test callers retain their existing callback semantics.
			var guardErr error
			if w.postReservationGuard6488_17 != nil {
				guardErr = w.postReservationGuard6488_17(ctx, claim)
			} else {
				guardErr = w.confirmedRecovery(ctx)
			}
			if guardErr != nil {
				if w.metrics != nil {
					w.metrics.IncWorkerBatchFailed()
				}
				return joinWorkerCancellation1934(ctx, fmt.Errorf("confirmed signed recovery after reservation for claim %s: %w", claim.ID, guardErr))
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		// Impl26/3110: dequeue is a durable state mutation and can overlap
		// another process changing the canonical chain evidence. The earlier
		// read-only audit cannot authorize Send after reservation. Repeat the
		// audit at the last safe pre-broadcast boundary; on error preserve the
		// sending reservation for reconciliation, never release/requeue it.
		if w.canonicalAuditConfigured {
			if err := w.canonicalAudit(ctx); err != nil {
				if w.metrics != nil {
					w.metrics.IncWorkerBatchFailed()
				}
				return joinWorkerCancellation1934(ctx, fmt.Errorf("canonical audit after reservation for claim %s: %w", claim.ID, err))
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		tx, sendErr := w.sender.Send(ctx, claim)
		if sendErr != nil {
			if w.metrics != nil {
				w.metrics.IncQueueSendFailed()
			}
			w.log.Warn("worker: send failed", "claim_id", claim.ID, "error", sendErr)
			// Iter3821: canonical audit mode also means real chain evidence matters; a
			// generic RPC error cannot authorize requeue even without recovery mode.
			// Iter493: in production recovery mode, a generic sender error is NOT
			// proof of pre-broadcast rejection. Only a separate, verified
			// pre-submission protocol could safely authorize Fail/requeue.
			// A broadcast RPC failure does not prove that the network rejected
			// the signed transaction. Leave the claim in `sending` for manual
			// or future hash-based reconciliation; never enqueue another payout.
			if w.confirmedRecoveryConfigured || w.canonicalAuditConfigured || tx.Hash != (common.Hash{}) || ctx.Err() != nil ||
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
		// Iter2502: every successful payout, including legacy worker adapters,
		// requires a durable transaction identity. Never acknowledge a hashless
		// success: that would turn an untraceable payment into a persisted ACK.
		// Iter494: production recovery requires a durable transaction identity.
		// A sender returning success without a hash cannot be safely
		// acknowledged as an on-chain payout. Preserve sending for review.
		if tx.Hash == (common.Hash{}) {
			return joinWorkerCancellation1934(ctx, fmt.Errorf("claim %s: sender reported success without a transaction hash; reconciliation required", claim.ID))
		}
		// Iter2557: a successful sender result is not permission to persist a
		// payout for a different recipient, amount or token. Legacy adapters
		// may return only a hash, so validate each supplied metadata field;
		// production senders populate all fields. A mismatch is ambiguous
		// post-broadcast evidence: retain sending for reconciliation, never Fail.
		if err := validateSenderPayoutEvidence2557(claim, tx); err != nil {
			return joinWorkerCancellation1934(ctx, fmt.Errorf("claim %s: sender payout evidence mismatch; reconciliation required: %w", claim.ID, err))
		}
		if priorClaim, duplicate := ackedHashes2505[tx.Hash]; duplicate {
			return joinWorkerCancellation1934(ctx, fmt.Errorf("claim %s: sender reused transaction hash already acknowledged for claim %s; reconciliation required", claim.ID, priorClaim))
		}
		// A successful RPC send must be acknowledged even if shutdown
		// cancelled ctx while the RPC was in flight. Bound this cleanup.
		persistCtx, persistCancel := context.WithTimeout(context.WithoutCancel(ctx), postSendPersistenceTimeout)
		ackErr := w.queue.Ack(persistCtx, claim.ID, tx)
		persistCancel()
		if ackErr != nil {
			// Iter2750: a lost ACK response may conceal a successful commit.
			// An optional read-only store inspection can distinguish durable
			// evidence from an unresolved outcome, but MUST NOT turn the batch
			// into success or authorize another broadcast. Always fail stop.
			if inspector, ok := w.queue.(interface {
				InspectDurableAck2749(context.Context, string, common.Hash) (bool, error)
			}); ok {
				inspectCtx, inspectCancel := context.WithTimeout(context.WithoutCancel(ctx), postSendPersistenceTimeout)
				committed, inspectErr := inspector.InspectDurableAck2749(inspectCtx, claim.ID, tx.Hash)
				inspectCancel()
				if inspectErr != nil {
					ackErr = errors.Join(ackErr, fmt.Errorf("durable ACK inspection inconclusive: %w", inspectErr))
				} else if committed {
					ackErr = fmt.Errorf("ACK response failed but matching durable commit was verified; stop for reconciliation: %w", ackErr)
				} else {
					// Iter3837: a negative readback is not proof that the
					// transaction was never broadcast. Preserve sending and
					// explicitly report the missing durable ACK for recovery.
					ackErr = fmt.Errorf("ACK response failed and matching durable commit was not observed; stop for reconciliation: %w", ackErr)
				}
			}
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
		// Iter3841: even a nil ACK error is not proof of durable persistence
		// when the queue exposes an authoritative readback. A broken adapter
		// may report success before its transaction commits. Never send the
		// next payout unless the committed claim/hash pair is observable.
		if inspector, ok := w.queue.(interface {
			InspectDurableAck2749(context.Context, string, common.Hash) (bool, error)
		}); ok {
			inspectCtx, inspectCancel := context.WithTimeout(context.WithoutCancel(ctx), postSendPersistenceTimeout)
			committed, inspectErr := inspector.InspectDurableAck2749(inspectCtx, claim.ID, tx.Hash)
			inspectCancel()
			if inspectErr != nil {
				return joinWorkerCancellation1934(ctx, fmt.Errorf("claim %s: successful ACK durable verification failed; reconciliation required: %w", claim.ID, inspectErr))
			}
			if !committed {
				return joinWorkerCancellation1934(ctx, fmt.Errorf("claim %s: successful ACK has no matching durable commit; reconciliation required", claim.ID))
			}
		}
		ackedHashes2505[tx.Hash] = claim.ID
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

// isActiveReservation2650 centralizes the fail-closed lifecycle check used by
// both normal reservation and canceled-reservation cleanup.
func isActiveReservation2650(status domain.ClaimStatus) bool {
	// Iter2650: only queued/sending can represent an active payout lease.
	// Received/validated/paused, unknown and empty states must not authorize
	// Send or release during cancellation: the adapter is inconsistent.
	return status == domain.ClaimStatusQueued || status == domain.ClaimStatusSending
}

// releaseCanceledReservation uses a fresh bounded cleanup context because the
// caller's canceled context cannot reliably release a persisted lease. Never
// send a payout when a reservation was canceled before sender invocation.
func (w *Worker) releaseCanceledReservation(ctx context.Context, id string, cancelErr error) error {
	if strings.TrimSpace(id) == "" {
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

// validateSenderPayoutEvidence2557 checks nonempty sender-supplied fields
// without interpreting absent legacy metadata as proof of a mismatch.
// The hash is checked separately before this function is invoked.
func validateSenderPayoutEvidence2557(claim domain.Claim, tx domain.Transaction) error {
	// Iter2559: fail closed before ACK on contradictory transaction lifecycle
	// evidence, even for queue adapters that do not implement SQLite's guards.
	// A sender success only establishes a submitted transaction, never a mined
	// or terminal result. Do not Fail/requeue this potentially broadcast claim.
	if tx.Status != "" && tx.Status != domain.ClaimStatusSent {
		return errors.New("sender transaction status is not sent")
	}
	if tx.ValueWei != nil && (tx.ValueWei.Sign() < 0 || tx.ValueWei.BitLen() > 256) {
		return errors.New("sender transaction amount outside uint256")
	}
	if tx.TokenDecimals < 0 || tx.TokenDecimals > 255 {
		return errors.New("sender transaction decimals outside uint8")
	}
	if tx.BlockNumber > math.MaxInt64 || tx.GasUsed > math.MaxInt64 {
		return errors.New("sender transaction counters exceed durable int64")
	}
	// Iter2563: Send reports submission, not a mined receipt. A nonzero
	// block number or gas-used value is contradictory pre-ACK evidence,
	// even if the counter fits the durable SQLite integer representation.
	// Preserve the reserved claim for reconciliation instead of persisting
	// a synthetic mined outcome as an acknowledged broadcast.
	if tx.BlockNumber != 0 || tx.GasUsed != 0 {
		return errors.New("sender reported mined receipt counters during submission")
	}
	// Iter2561: an adapter must not present only one side of a durable
	// transaction timestamp pair. Legacy hash-only adapters omit both; live
	// senders populate both. A partial pair is ambiguous post-broadcast
	// evidence and cannot authorize ACK.
	if tx.CreatedAt.IsZero() != tx.UpdatedAt.IsZero() {
		return errors.New("sender transaction timestamps incomplete")
	}
	if !tx.CreatedAt.IsZero() && !tx.UpdatedAt.IsZero() && tx.UpdatedAt.Before(tx.CreatedAt) {
		return errors.New("sender transaction timestamps reversed")
	}
	now := time.Now().UTC()
	if (!tx.CreatedAt.IsZero() && tx.CreatedAt.After(now)) || (!tx.UpdatedAt.IsZero() && tx.UpdatedAt.After(now)) {
		return errors.New("sender transaction timestamps in future")
	}
	// Impl26/3150: submission evidence cannot predate the durable claim it
	// supposedly paid. Both timestamps must be present to compare: hash-only
	// legacy adapters and claims with missing historical timestamps remain
	// compatible. A contradictory post-broadcast result must never be ACKed
	// or Failed/requeued, because the network outcome is already uncertain.
	if !claim.CreatedAt.IsZero() && !tx.CreatedAt.IsZero() && tx.CreatedAt.Before(claim.CreatedAt) {
		return errors.New("sender transaction predates durable claim creation")
	}
	// Impl26/3155: the durable reservation is the authorization boundary,
	// not merely the original intake timestamp. A transaction supposedly
	// submitted before the latest durable reservation mutation cannot be
	// causally attributed to this lease. Preserve it for reconciliation;
	// post-broadcast ambiguity must never trigger Fail or a second payout.
	// Missing historical timestamps remain compatible with legacy adapters.
	if !claim.UpdatedAt.IsZero() && !tx.CreatedAt.IsZero() && tx.CreatedAt.Before(claim.UpdatedAt) {
		return errors.New("sender transaction predates durable reservation update")
	}
	// Impl26/3176: the durable retry gate is an authorization boundary as
	// well as a scheduler. An adapter may return a transaction timestamp
	// predating the claim's permitted next attempt even when it postdates
	// UpdatedAt. Never ACK that contradictory post-broadcast evidence;
	// preserve sending for reconciliation, not a second payout.
	if claim.NextAttemptAt != nil && !tx.CreatedAt.IsZero() && tx.CreatedAt.Before(*claim.NextAttemptAt) {
		return errors.New("sender transaction predates durable retry eligibility")
	}
	if tx.To != (common.Address{}) && tx.To != claim.Address {
		return errors.New("recipient differs from reserved claim")
	}
	if tx.ValueWei != nil && (claim.AmountWei == nil || tx.ValueWei.Sign() < 0 || tx.ValueWei.Cmp(claim.AmountWei) != 0) {
		return errors.New("amount differs from reserved claim")
	}
	if tx.TokenType != "" && tx.TokenType != claim.TokenType &&
		!(tx.TokenType == domain.TokenTypeNative && claim.TokenType == "") {
		return errors.New("token type differs from reserved claim")
	}
	// Impl26/3190: token ID or symbol also explicitly identifies ERC20
	// evidence even if the adapter omitted TokenType. Such partial evidence
	// cannot authorize ACK without binding the durable contract.
	// Impl26/3186: an explicit ERC20 sender identity must bind the actual
	// contract, not just the token type. Hash-only legacy senders omit all
	// token metadata and remain compatible; an explicit ERC20 declaration
	// without a contract is ambiguous after broadcast and cannot be ACKed.
	if claim.TokenType == domain.TokenTypeERC20 && tx.TokenAddress == (common.Address{}) &&
		(tx.TokenType == domain.TokenTypeERC20 || tx.TokenID != "" || tx.TokenSymbol != "") {
		return errors.New("explicit ERC20 sender identity missing contract address")
	}
	if tx.TokenAddress != (common.Address{}) && tx.TokenAddress != claim.TokenAddress {
		return errors.New("token address differs from reserved claim")
	}
	if tx.TokenID != "" && tx.TokenID != claim.TokenID {
		return errors.New("token ID differs from reserved claim")
	}
	if tx.TokenSymbol != "" && tx.TokenSymbol != claim.TokenSymbol {
		return errors.New("token symbol differs from reserved claim")
	}
	// Impl26/3162: zero decimals is a real ERC20 value, not always an
	// omitted legacy field. Once the sender explicitly supplies ERC20 token
	// identity, compare decimals even when they are zero. Hash-only legacy
	// adapters still omit token identity and remain compatible.
	// Impl26/3166: some sender adapters identify ERC20 via contract/token
	// metadata while leaving TokenType empty. Such evidence is not hash-only:
	// an explicit token contract, ID or symbol makes zero decimals meaningful.
	// Never ACK a different precision merely because TokenType was omitted.
	if (tx.TokenDecimals != 0 || tx.TokenType == domain.TokenTypeERC20 ||
		(claim.TokenType == domain.TokenTypeERC20 &&
			(tx.TokenAddress != (common.Address{}) || tx.TokenID != "" || tx.TokenSymbol != ""))) && tx.TokenDecimals != claim.TokenDecimals {
		return errors.New("token decimals differ from reserved claim")
	}
	return nil
}

// signedReservationIDs2638 scans the entire malformed adapter response before
// releasing any lease. An adapter can return the same ID twice with conflicting
// snapshots (unsent first, signed second). The signed snapshot wins regardless
// of order: releasing the first copy could reopen an already-broadcast payout.
func signedReservationIDs2638(claims []domain.Claim) map[string]struct{} {
	return signedReservationIDsAt3141(claims, time.Now())
}

// signedReservationIDsAt3141 uses the same time reference for every member
// of a malformed adapter response. A retry deadline cannot make one copy
// eligible and another ineligible during the same cleanup decision.
func signedReservationIDsAt3141(claims []domain.Claim, now time.Time) map[string]struct{} {
	protected := make(map[string]struct{})
	first := make(map[string]domain.Claim, len(claims))
	for _, claim := range claims {
		if claim.Transaction != nil || !validUnsentReservationAt3140(claim, now) {
			// Iter2651: an invalid lifecycle anywhere in a malformed batch
			// protects every snapshot of this durable ID from release.
			protected[claim.ID] = struct{}{}
		}
		if previous, exists := first[claim.ID]; exists {
			// Iter2640: an adapter returning two incompatible economic
			// identities under one durable ID is not evidence of an unsent
			// lease. Preserve it for operator reconciliation, regardless of
			// response order; never release based on the first snapshot.
			// Impl26/3115: a durable claim ID also binds its campaign and
			// invitation provenance. Conflicting snapshots of these fields
			// cannot justify releasing a lease, even when payout economics
			// happen to match. An adapter may have mixed two persisted rows.
			if previous.Address != claim.Address || previous.TokenID != claim.TokenID ||
				previous.CampaignID != claim.CampaignID || previous.InvitationCode != claim.InvitationCode ||
				// Impl26/3118: retry scheduling and creation identity are durable
				// reservation metadata. Divergent copies can represent different
				// revisions of the same lease, not an unsent release authorization.
				previous.RetryCount != claim.RetryCount || previous.Reason != claim.Reason ||
				!equalOptionalTime3118(previous.NextAttemptAt, claim.NextAttemptAt) ||
				!previous.CreatedAt.Equal(claim.CreatedAt) ||
				// Impl26/3122: updated-at is the persisted revision boundary. Two
				// snapshots with different revisions cannot authorize lease release.
				!previous.UpdatedAt.Equal(claim.UpdatedAt) ||
				previous.TokenSymbol != claim.TokenSymbol || previous.Status != claim.Status ||
				previous.TokenType != claim.TokenType || previous.TokenAddress != claim.TokenAddress ||
				previous.TokenDecimals != claim.TokenDecimals ||
				(previous.AmountWei == nil) != (claim.AmountWei == nil) ||
				(previous.AmountWei != nil && previous.AmountWei.Cmp(claim.AmountWei) != 0) {
				protected[claim.ID] = struct{}{}
			}
		} else {
			first[claim.ID] = claim
		}
	}
	return protected
}

// equalOptionalTime3118 treats two absent retry timestamps as equal, while
// requiring the same instant when both snapshots carry a scheduling deadline.
func equalOptionalTime3118(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

// validUnsentReservation2652 is deliberately stricter than merely observing
// queued/sending. Malformed queue responses are untrusted snapshots: an absent
// recipient, impossible amount or unsupported token identity is not proof of
// an unsent lease. Never release such a claim automatically, including when
// cancellation races with reservation. The durable store/operator must decide
// whether the identity is safe to recycle after reconciling the journal.
func validUnsentReservation2652(claim domain.Claim) bool {
	return validUnsentReservationAt3140(claim, time.Now())
}

// validUnsentReservationAt3140 evaluates every temporal constraint against one
// instant. A single adapter snapshot must not change from invalid to valid
// halfway through its validation merely because the clock crosses a retry
// deadline; callers make one fail-closed decision for that snapshot.
func validUnsentReservationAt3140(claim domain.Claim, now time.Time) bool {
	if !isActiveReservation2650(claim.Status) || claim.ID == "" || strings.TrimSpace(claim.ID) != claim.ID ||
		// Impl26/3146: control characters are not durable claim identities. They
		// can split audit/log records and make reconciliation ambiguous. Preserve
		// the lease instead of sending or automatically releasing it.
		// Impl26/3173: invalid UTF-8 and Unicode line/paragraph separators can
		// create ambiguous durable identities or split audit records without
		// being classified as Cc/Cf. Do not send or release these leases.
		!utf8.ValidString(claim.ID) ||
		strings.IndexFunc(claim.ID, func(r rune) bool {
			return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r)
		}) >= 0 ||
		claim.Address == (common.Address{}) || claim.AmountWei == nil ||
		// Impl26/3120: a negative durable retry count cannot be a valid
		// queued/sending lease; preserve it for reconciliation, never send or release.
		claim.RetryCount < 0 ||
		// Impl26/3132: an adapter snapshot dated in the future is not a
		// trustworthy durable reservation. As with the sender ACK timestamps,
		// do not authorize a payout or automatic lease release from it. Legacy
		// zero-valued timestamps remain accepted.
		(!claim.CreatedAt.IsZero() && claim.CreatedAt.After(now)) ||
		(!claim.UpdatedAt.IsZero() && claim.UpdatedAt.After(now)) ||
		// Impl26/3129: a scheduled retry is not yet eligible for broadcast.
		// A broken queue adapter must not bypass its durable retry deadline;
		// preserve the lease for reconciliation rather than requeueing it.
		(claim.NextAttemptAt != nil && claim.NextAttemptAt.After(now)) ||
		// Impl26/3136: a retry deadline cannot precede the durable claim
		// creation instant. This is inconsistent adapter metadata and must
		// not authorize Send or automatic release. Missing legacy creation
		// timestamps remain supported.
		(claim.NextAttemptAt != nil && !claim.CreatedAt.IsZero() && claim.NextAttemptAt.Before(claim.CreatedAt)) ||
		// Impl26/3125: a durable revision cannot precede its creation. Such a
		// snapshot may be stale/corrupt; neither broadcast nor lease release
		// is safe without reconciling the persisted record. Legacy records
		// with absent timestamps remain compatible.
		(!claim.CreatedAt.IsZero() && !claim.UpdatedAt.IsZero() && claim.UpdatedAt.Before(claim.CreatedAt)) ||
		claim.AmountWei.Sign() <= 0 || claim.AmountWei.BitLen() > 256 ||
		(claim.TokenType != "" && claim.TokenType != domain.TokenTypeNative && claim.TokenType != domain.TokenTypeERC20) {
		return false
	}
	if claim.TokenType == domain.TokenTypeERC20 && (claim.TokenAddress == (common.Address{}) || claim.TokenDecimals < 0 || claim.TokenDecimals > 255) {
		return false
	}
	// Iter2654: a native reservation carrying an ERC20 contract address or
	// token metadata is economically ambiguous even without a signed tx.
	// The malformed-adapter cleanup must not reopen that durable identity.
	if (claim.TokenType == "" || claim.TokenType == domain.TokenTypeNative) &&
		(claim.TokenAddress != (common.Address{}) || !validNativeMetadata2989(claim.TokenID, claim.TokenDecimals)) {
		return false
	}
	return true
}

// validNativeMetadata2989 accepts only the two durable representations
// generated by legacy/native request paths. It does not allow arbitrary
// token IDs or decimals to be silently sent as native currency.
func validNativeMetadata2989(id string, decimals int) bool {
	return (id == "" && decimals == 0) || (id == "native" && decimals == 18)
}
