package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// FencedRecoveryBatchSummary records progress of an explicitly invoked,
// bounded, fail-closed recovery pass. It never implies that unresolved
// transfers may be retried or that their nonces may be released.
type FencedRecoveryBatchSummary struct {
	Inspected  int
	Resolved   int
	Unresolved int
}

// ReconcileConfirmedSignedTransactionsFenced is an opt-in operator operation.
// It uses one caller-owned fence for a bounded snapshot of unresolved signed
// attempts, rechecks the fence for every claim, and stops at the first error.
// Missing/reverted/immature receipts remain unresolved; no broadcasts occur.
// The caller is responsible for acquiring, renewing and releasing the lease.
// This API is intentionally not connected to the production worker.
func (s *Store) ReconcileConfirmedSignedTransactionsFenced(ctx context.Context, client chain.ChainClient, minConfirmations uint64, token ReconciliationFence, maxClaims int) (FencedRecoveryBatchSummary, error) {
	return s.reconcileConfirmedSignedTransactionsWithToken2169(ctx, client, minConfirmations, func() ReconciliationFence { return token }, maxClaims)
}

func (s *Store) reconcileConfirmedSignedTransactionsWithToken2169(ctx context.Context, client chain.ChainClient, minConfirmations uint64, liveToken func() ReconciliationFence, maxClaims int, continuity ...func() bool) (FencedRecoveryBatchSummary, error) {
	var result FencedRecoveryBatchSummary
	// Iter2172: a missing provider is rejected without invoking callbacks.
	if liveToken == nil {
		return result, errors.New("fenced reconciliation requires live token provider")
	}
	// Iter2177: validate the operator invocation before calling an external
	// authority provider. A malformed or cancelled request must not invoke
	// callbacks with side effects, and must never consume an authority token.
	// Iter433: a missing store is an operator error, never a panic.
	if s == nil || s.db == nil {
		return result, errors.New("fenced reconciliation requires sqlite store")
	}
	// Iter751: a missing context must not panic during an operator recovery.
	if ctx == nil {
		return result, errors.New("fenced reconciliation requires context")
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if nilChainClient328(client) || minConfirmations == 0 || minConfirmations > math.MaxInt64 || maxClaims <= 0 || maxClaims > 1000 {
		return result, errors.New("invalid fenced reconciliation batch input")
	}
	if canonical, ok := client.(chain.CanonicalHeaderClient); !ok || nilReconciliationClient806(canonical) {
		return result, errors.New("fenced reconciliation requires canonical header RPC")
	}
	// Iter2177: only a structurally valid, live invocation may consult the
	// authority provider. A token is still checked against SQLite below.
	token := liveToken()
	if token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return result, errors.New("invalid fenced reconciliation batch input")
	}
	if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
		return result, fmt.Errorf("fenced reconciliation lease: %w", err)
	}
	// Iter2182: a recovery pass is bound to one immutable lease generation.
	// Heartbeat renewals may extend ExpiresAt, but a provider must never
	// silently switch the pass to a different owner or generation after
	// authority was lost. A zero token forces all nested fenced operations
	// to fail closed without authorizing a commit under the replacement lease.
	initialToken := token
	// Iter2228: once the provider reports a different owner/generation, the
	// original pass is irrevocably invalid. Do not allow an ABA-style provider
	// sequence (original -> successor -> original) to resurrect authority.
	// The provider is invoked synchronously by this batch; no concurrent
	// callback invocation is permitted by the reconciliation contract.
	stableToken := pinnedRecoveryToken2525(liveToken, initialToken, continuity...)
	attempts, err := s.listUnresolvedSignedAttemptsLimited323(ctx, maxClaims+1)
	if err != nil {
		return result, fmt.Errorf("list signed attempts: %w", err)
	}
	// Refuse a truncated snapshot: callers must know the full pending scope.
	if err := ctx.Err(); err != nil {
		return result, err
	}
	// Iter2184: the journal query may block while the heartbeat renews the
	// lease or another process takes over. Re-read the live, generation-pinned
	// token after the query; the initial token is not authority for this point.
	if err := s.validateReconciliationFenceRead321(ctx, stableToken()); err != nil {
		return result, fmt.Errorf("fenced reconciliation lease lost after journal snapshot: %w", err)
	}
	if len(attempts) > maxClaims {
		return result, fmt.Errorf("fenced reconciliation has %d attempts, exceeds maxClaims %d", len(attempts), maxClaims)
	}
	// Iter336: enforce the exclusive sending contract before any RPC.
	if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
		return result, fmt.Errorf("fenced recovery preflight: %w", err)
	}
	// Iter2629: validate the complete journal identity set before any RPC.
	// A corrupted historical snapshot may contain two claims sharing the same
	// EVM transaction or sender/chain nonce. Resolving either one would make
	// attribution ambiguous; no partial batch confirmations are authorized.
	if err := validateRecoverySnapshotIdentity2629(attempts); err != nil {
		return result, err
	}
	// Iter5205: record and validate the entire bounded RPC observation set
	// before authorizing the first terminal payout transition. A later RPC
	// failure must not make an earlier claim durable merely because it was
	// enumerated first. Observations remain diagnostic; every terminal
	// transition still performs its own fresh canonical inspection and fenced
	// SQLite commit. A lease handoff invalidates this preflight immediately.
	type preparedObservation5205 struct {
		inspection *SendingRPCInspection
		id         int64
	}
	prepared := make(map[string]preparedObservation5205, len(attempts))
	for _, attempt := range attempts {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		token = stableToken()
		if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
			return result, fmt.Errorf("fenced reconciliation lease lost during batch preflight: %w", err)
		}
		if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
			return result, fmt.Errorf("fenced recovery snapshot changed during batch preflight: %w", err)
		}
		result.Inspected++
		inspected, observationID, err := s.inspectAndRecordSendingObservationWithToken2169(ctx, client, attempt.ClaimID, minConfirmations, stableToken)
		if err != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("inspect claim %q: %w", attempt.ClaimID, err)
		}
		if err := ctx.Err(); err != nil {
			result.Unresolved = result.Inspected
			return result, err
		}
		if observationID <= 0 || validateBatchObservation1322(inspected, attempt) != nil ||
			validateFencedBatchTerminalPreflight5208(inspected, minConfirmations) != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("invalid recorded observation for claim %q", attempt.ClaimID)
		}
		if err := s.validateReconciliationFenceRead321(ctx, stableToken()); err != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("fenced reconciliation lease lost after observation: %w", err)
		}
		// Iter5218: recording an RPC observation can block while another
		// operator changes the signed journal. Check the original inventory
		// immediately after that external boundary, before retaining evidence
		// for a future commit. The canonical barrier checks it again later.
		if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("fenced recovery journal changed after observation: %w", err)
		}
		prepared[attempt.ClaimID] = preparedObservation5205{inspection: inspected, id: observationID}
	}
	// Iter5217: perform a read-only canonical barrier for every initially
	// terminal candidate before the first durable resolution. Recording all
	// observations alone is insufficient: a receipt may disappear, be
	// reorganized or produce an RPC error while another claim is inspected.
	// This barrier detects those already-observable failures without committing
	// an earlier payout. Per-claim resolution still repeats the RPC inspection
	// immediately before its fenced SQLite transaction; this is not a global
	// atomic commit across independent chain reads.
	for _, attempt := range attempts {
		if err := ctx.Err(); err != nil {
			result.Unresolved = result.Inspected
			return result, err
		}
		observed := prepared[attempt.ClaimID].inspection
		if !observed.Chain.ReceiptFound || !observed.Chain.Confirmed || observed.Chain.Reverted || observed.Chain.Confirmations < minConfirmations {
			continue
		}
		if err := s.validateReconciliationFenceRead321(ctx, stableToken()); err != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("fenced reconciliation lease lost during canonical barrier: %w", err)
		}
		if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("fenced recovery journal changed during canonical barrier: %w", err)
		}
		fresh, err := s.InspectUnresolvedSendingOnChain(ctx, client, attempt.ClaimID, minConfirmations)
		if err != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("canonical barrier claim %q: %w", attempt.ClaimID, err)
		}
		// Iter5218: RPC is an external, potentially blocking boundary. A
		// concurrent operator may change the signed journal while the canonical
		// header/receipt is being fetched. Reject that drift *within* the
		// precommit barrier, rather than relying solely on the next candidate's
		// preflight or on the later per-claim commit. A cancelled call must not
		// proceed to evaluate the stale evidence or consult further authority.
		if err := ctx.Err(); err != nil {
			result.Unresolved = result.Inspected
			return result, err
		}
		if err := s.validateReconciliationFenceRead321(ctx, stableToken()); err != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("fenced reconciliation lease lost after canonical RPC: %w", err)
		}
		if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("fenced recovery journal changed after canonical RPC: %w", err)
		}
		if err := validateBatchObservation1322(fresh, attempt); err != nil ||
			validateFencedBatchTerminalPreflight5208(fresh, minConfirmations) != nil ||
			!fresh.Chain.ReceiptFound || !fresh.Chain.Confirmed || fresh.Chain.Reverted ||
			fresh.Chain.Confirmations < minConfirmations ||
			fresh.Chain.Hash != observed.Chain.Hash || fresh.Chain.BlockHash != observed.Chain.BlockHash ||
			fresh.Chain.BlockNumber != observed.Chain.BlockNumber || fresh.Chain.GasUsed != observed.Chain.GasUsed ||
			fresh.Chain.ReceiptStatus != observed.Chain.ReceiptStatus ||
			fresh.Chain.ReceiptEvidenceHash != observed.Chain.ReceiptEvidenceHash ||
			!fresh.Evidence.UpdatedAt.Equal(observed.Evidence.UpdatedAt) {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("canonical barrier evidence changed for claim %q", attempt.ClaimID)
		}
		if err := s.validateReconciliationFenceRead321(ctx, stableToken()); err != nil {
			result.Unresolved = result.Inspected
			return result, fmt.Errorf("fenced reconciliation lease lost after canonical barrier: %w", err)
		}
	}
	resolvedProofs := make(map[string]int64, len(attempts))
	for _, attempt := range attempts {
		// Iter2178: a cancelled batch must not invoke an external token
		// provider, even after a valid initial snapshot.
		if err := ctx.Err(); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, err
		}
		token = stableToken()
		if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("fenced reconciliation lease lost: %w", err)
		}
		// Iter337: a previously valid snapshot cannot authorize a later RPC.
		// Recheck the live sending inventory and the signed journal identity.
		if err := s.validateExclusiveRecoverySnapshot336(ctx, attempts); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("fenced recovery snapshot changed: %w", err)
		}
		// The preflight persisted one observation for each candidate. Do not
		// repeat that write: a second observation would supersede its proof.
		observation := prepared[attempt.ClaimID]
		inspected, observationID := observation.inspection, observation.id
		if err := ctx.Err(); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, err
		}
		token = stableToken()
		if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("fenced reconciliation lease lost before confirmation: %w", err)
		}
		if !inspected.Chain.ReceiptFound || !inspected.Chain.Confirmed || inspected.Chain.Reverted || inspected.Chain.Confirmations < minConfirmations {
			result.Unresolved++
			continue
		}
		// Reuse the exact persisted observation; perform one fresh canonical
		// inspection before fenced commit without writing duplicate evidence.
		if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("fenced reconciliation lease lost before confirmation: %w", err)
		}
		if err := s.resolveRecordedConfirmedInspectionWithToken2173(ctx, client, attempt.ClaimID, minConfirmations, stableToken, inspected, observationID); err != nil {
			result.Unresolved = result.Inspected - result.Resolved
			return result, fmt.Errorf("resolve claim %q: %w", attempt.ClaimID, err)
		}
		result.Resolved++
		resolvedProofs[attempt.ClaimID] = observationID
	}
	// Iter2180: a cancellation after the last RPC must not invoke an
	// external authority callback at batch completion.
	if err := ctx.Err(); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, err
	}
	token = stableToken()
	// Iter364: even an empty batch or a final unresolved receipt must not
	// report success after the operator lease was lost during RPC activity.
	if err := ctx.Err(); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, err
	}
	if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, fmt.Errorf("fenced reconciliation lease lost at completion: %w", err)
	}
	// Iter1330: the last RPC can mutate the journal after the per-claim
	// preflight. Even a wholly unresolved batch must not report a clean
	// snapshot when the signed inventory changed during that final RPC.
	remaining, err := s.listUnresolvedSignedAttemptsLimited323(ctx, maxClaims+1)
	if err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, fmt.Errorf("fenced recovery final journal read: %w", err)
	}
	// Iter2186: the final journal query is an independent SQLite read and may
	// overlap a lease handoff. Revalidate the pinned, live authority before
	// trusting its result or reporting a journal-integrity error. A successor
	// lease must never be inherited by this recovery pass.
	if err := ctx.Err(); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, err
	}
	if err := s.validateReconciliationFenceRead321(ctx, stableToken()); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, fmt.Errorf("fenced reconciliation lease lost after final journal read: %w", err)
	}
	// Iter5226: validate the entire final identity set independently of its
	// cardinality. A replacement claim with the same count is not continuity.
	if err := validateFinalRecoveryJournal5226(attempts, remaining, resolvedProofs, result.Unresolved); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, err
	}
	if err := s.validateExclusiveRecoverySnapshot336(ctx, remaining); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, fmt.Errorf("fenced recovery snapshot changed at completion: %w", err)
	}
	// Iter1353: a resolved claim disappearing from the pending journal is not
	// sufficient evidence of a successful payout. Require its exact durable
	// confirmation proof and terminal request state before reporting success.
	// Iter2181: the final proof scan must not consult a callback after
	// cancellation, even when the preceding inventory scan succeeded.
	if err := ctx.Err(); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, err
	}
	token = stableToken()
	if err := s.validateResolvedBatchProofs1372(ctx, token, resolvedProofs, minConfirmations); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, fmt.Errorf("fenced recovery final confirmation proofs: %w", err)
	}
	// Iter1331: final snapshot validation opens its own SQLite read transaction.
	// A lease can be revoked or expire while that transaction runs; do not
	// report operator success without checking the authority once more.
	if err := ctx.Err(); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, err
	}
	token = stableToken()
	if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, fmt.Errorf("fenced reconciliation lease lost after final snapshot: %w", err)
	}
	// Iter2418: the final SQLite fence read may succeed just before the
	// published deadline. Never report successful recovery after that deadline
	// has passed, even if the last read returned without a driver error.
	// This is a final rejection barrier; all writes remain independently fenced.
	if err := validateFenceReadCompletion2415(ctx, token, time.Now().UTC()); err != nil {
		result.Unresolved = result.Inspected - result.Resolved
		return result, fmt.Errorf("fenced recovery authority lost at return: %w", err)
	}
	return result, nil
}

// validateFinalRecoveryJournal5226 verifies that only claims actually resolved
// by this pass disappeared. This is a read-only identity check, not a proof of
// chain finality; the caller separately verifies each durable confirmation.
func validateFinalRecoveryJournal5226(original, remaining []UnresolvedSignedAttempt, resolved map[string]int64, expectedUnresolved int) error {
	if len(remaining) != expectedUnresolved {
		return errors.New("fenced recovery final journal cardinality changed")
	}
	before := make(map[string]UnresolvedSignedAttempt, len(original))
	// Iter5246: the original snapshot must not assign the same signed
	// transaction to different claims. A valid final cardinality alone cannot
	// certify ownership when the initial inventory was ambiguous.
	seenHashes := make(map[common.Hash]string, len(original))
	// Iter5247: a repeated signed envelope is equally ambiguous even if
	// a corrupted ledger advertises different transaction hashes.
	seenEnvelopes := make(map[string]string, len(original))
	// Iter5252: distinct envelopes can still compete for the same EVM nonce.
	// An exclusive recovery snapshot must never attribute that nonce to
	// different claims, even when hashes and signed bytes differ.
	seenNonces := make(map[string]string, len(original))
	for _, attempt := range original {
		if attempt.ClaimID == "" {
			return errors.New("empty claim in original signed journal")
		}
		if _, exists := before[attempt.ClaimID]; exists {
			return fmt.Errorf("duplicate claim %q in original signed journal", attempt.ClaimID)
		}
		if attempt.Hash != (common.Hash{}) {
			if previous, exists := seenHashes[attempt.Hash]; exists {
				return fmt.Errorf("signed transaction hash reused by claims %q and %q", previous, attempt.ClaimID)
			}
			seenHashes[attempt.Hash] = attempt.ClaimID
		}
		if len(attempt.Signed) != 0 {
			key := string(attempt.Signed)
			if previous, exists := seenEnvelopes[key]; exists {
				return fmt.Errorf("signed transaction envelope reused by claims %q and %q", previous, attempt.ClaimID)
			}
			seenEnvelopes[key] = attempt.ClaimID
		}
		if attempt.Sender != (common.Address{}) && attempt.ChainID > 0 {
			key := fmt.Sprintf("%d/%s/%d", attempt.ChainID, attempt.Sender.Hex(), attempt.Nonce)
			if previous, exists := seenNonces[key]; exists {
				return fmt.Errorf("signed transaction nonce reused by claims %q and %q", previous, attempt.ClaimID)
			}
			seenNonces[key] = attempt.ClaimID
		}
		before[attempt.ClaimID] = attempt
	}
	seen := make(map[string]struct{}, len(remaining))
	for _, attempt := range remaining {
		if attempt.ClaimID == "" {
			return errors.New("empty claim in final signed journal")
		}
		if _, exists := seen[attempt.ClaimID]; exists {
			return fmt.Errorf("duplicate claim %q in final signed journal", attempt.ClaimID)
		}
		seen[attempt.ClaimID] = struct{}{}
		prior, exists := before[attempt.ClaimID]
		if !exists || prior.Hash != attempt.Hash || prior.Nonce != attempt.Nonce ||
			prior.Sender != attempt.Sender || prior.ChainID != attempt.ChainID ||
			!prior.PreparedAt.Equal(attempt.PreparedAt) || !bytes.Equal(prior.Signed, attempt.Signed) {
			return errors.New("fenced recovery final signed journal identity changed")
		}
		if _, wasResolved := resolved[attempt.ClaimID]; wasResolved {
			return fmt.Errorf("resolved claim %q remains in final signed journal", attempt.ClaimID)
		}
	}
	// Iter5237: one durable signed-attempt proof cannot justify resolving
	// two different claims in a single recovery pass.
	seenProofs := make(map[int64]string, len(resolved))
	for claim, proof := range resolved {
		if previous, exists := seenProofs[proof]; exists {
			return fmt.Errorf("signed attempt proof %d reused for claims %q and %q", proof, previous, claim)
		}
		seenProofs[proof] = claim
		if proof <= 0 {
			return fmt.Errorf("invalid resolved proof for claim %q", claim)
		}
		if _, exists := before[claim]; !exists {
			return fmt.Errorf("resolved claim %q absent from original journal", claim)
		}
	}
	if len(original) != len(remaining)+len(resolved) {
		return errors.New("fenced recovery final journal resolution count changed")
	}
	return nil
}

// pinnedRecoveryToken2525 permits a long-running renewing operator to bridge an
// old *observation* expiry only when its heartbeat supplies an independently
// tracked, uninterrupted publication history. Direct fenced callers retain the
// stricter original behavior; a later token alone is never continuity proof.
func pinnedRecoveryToken2525(provider func() ReconciliationFence, initial ReconciliationFence, continuity ...func() bool) func() ReconciliationFence {
	if len(continuity) == 0 || continuity[0] == nil {
		return pinnedRecoveryToken2228(provider, initial)
	}
	proof := continuity[0]
	// Iter2540: a continuity witness only proves renewals after the pass was
	// pinned. It cannot legitimize a token that was already expired (or
	// malformed) at the moment the pass was created. Latch that invalid
	// starting authority before consulting any later heartbeat publication.
	lost := initial.Owner == "" || initial.Generation <= 0 ||
		initial.ExpiresAt.IsZero() || !initial.ExpiresAt.After(time.Now())
	lastExpiry := initial.ExpiresAt
	return func() ReconciliationFence {
		if lost {
			return ReconciliationFence{}
		}
		// Proof must be checked before and after the provider. This also
		// rejects a heartbeat that loses authority while the provider blocks.
		if !proof() {
			lost = true
			return ReconciliationFence{}
		}
		current := provider()
		if !proof() || current.Owner != initial.Owner || current.Generation != initial.Generation ||
			current.ExpiresAt.IsZero() || !current.ExpiresAt.After(time.Now()) ||
			current.ExpiresAt.Before(lastExpiry) {
			lost = true
			return ReconciliationFence{}
		}
		lastExpiry = current.ExpiresAt
		return current
	}
}

// pinnedRecoveryToken2228 latches the first observed ownership mismatch.
// Renewals may change ExpiresAt, but a pass cannot adopt another generation
// and cannot become valid again after a mismatch has been observed.
func pinnedRecoveryToken2228(provider func() ReconciliationFence, initial ReconciliationFence) func() ReconciliationFence {
	lost := false
	lastExpiry := initial.ExpiresAt
	return func() ReconciliationFence {
		if lost {
			return ReconciliationFence{}
		}
		// Iter2416: a renewal cannot resurrect a recovery pass after the
		// *previously observed* lease has expired. Even if the provider now
		// reports a later expiry for the same owner/generation, there was a
		// period with no authority. Latch that loss before invoking the
		// provider, including across delayed RPC or SQLite work.
		now := time.Now()
		if lastExpiry.IsZero() || !lastExpiry.After(now) {
			lost = true
			return ReconciliationFence{}
		}
		current := provider()
		// Iter2417: the provider itself may block across the previously
		// published deadline. Its eventual renewal is not retrospective
		// authority for the interval spent waiting.
		if !lastExpiry.After(time.Now()) {
			lost = true
			return ReconciliationFence{}
		}
		// Iter2232: the heartbeat may extend a lease, never roll back the
		// published expiry. A stale token from an earlier heartbeat is not
		// proof of current authority even if owner/generation are unchanged.
		// Latch this regression exactly like an ownership handoff so that an
		// ABA provider cannot restore an already rejected recovery pass.
		// Iter2409: a token provider can return a structurally matching but
		// already expired heartbeat publication. Latch expiry loss before any
		// further authority-provider calls; a later renewal cannot resurrect
		// the same recovery pass after its authority window closed.
		if current.Owner != initial.Owner || current.Generation != initial.Generation ||
			current.ExpiresAt.IsZero() || !current.ExpiresAt.After(time.Now()) ||
			(!lastExpiry.IsZero() && current.ExpiresAt.Before(lastExpiry)) {
			lost = true
			return ReconciliationFence{}
		}
		lastExpiry = current.ExpiresAt
		return current
	}
}

// validateReconciliationFenceRead321 checks the lease without changing it.
// State-changing operations independently revalidate under a writer lock.
func (s *Store) validateReconciliationFenceRead321(ctx context.Context, token ReconciliationFence) error {
	// Iter788: this helper is also used by operator preflights. Reject
	// malformed dependencies and tokens before opening a transaction;
	// no nil receiver, nil context, or cancelled context may reach SQL.
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("reconciliation fence read requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return errors.New("invalid reconciliation fence read token")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return err
	}
	// Iter2410: successful SQLite reads do not override a cancellation that
	// arrives while the driver is returning the lease row. An operator may
	// not treat a stale read as authorization to begin another RPC step.
	// Iter2415: ValidateReconciliationFenceTx checked expiry inside the
	// transaction, but a slow SQLite read can cross that expiry before the
	// caller receives success. Recheck the *published* token after the read;
	// this is only a rejection barrier, not a substitute for writer fencing.
	return validateFenceReadCompletion2415(ctx, token, time.Now().UTC())
}

func validateFenceReadCompletion2415(ctx context.Context, token ReconciliationFence, now time.Time) error {
	if ctx == nil {
		return errors.New("reconciliation fence completion requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Iter2419: the completion barrier must reject malformed authority as
	// well as expired authority. It can be reused at independent return
	// boundaries without assuming an earlier SQLite validation succeeded.
	if token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return errors.New("invalid reconciliation fence at read completion")
	}
	if token.ExpiresAt.IsZero() || !token.ExpiresAt.After(now) {
		return errors.New("reconciliation fence expired after read")
	}
	return nil
}

// validateFencedBatchTerminalPreflight5208 rejects terminal evidence that the
// fenced resolver would necessarily reject later. The whole observation phase
// runs before the first payout commit; deferring these deterministic checks
// until resolution could otherwise leave a partially settled batch. Pending,
// immature and legitimately reverted receipts remain unresolved, not errors.
// This does not replace the fresh canonical RPC inspection before each commit.
func validateFencedBatchTerminalPreflight5208(report *SendingRPCInspection, minConfirmations uint64) error {
	if report == nil {
		return errors.New("missing fenced batch RPC inspection")
	}
	c := report.Chain
	// Iter5219: the observation recorder persists confirmation depth for every
	// receipt state, not just terminal successes. Reject non-representable
	// evidence before recording the batch as eligible for resolution. The
	// resolver cannot safely treat an overflowing immature/reverted receipt as
	// ordinary pending evidence.
	if c.Confirmations > math.MaxInt64 {
		return errors.New("fenced batch RPC confirmation depth exceeds durable range")
	}
	// Iter5220: Ethereum receipt status is binary. Do not silently classify an
	// unknown status as pending or a successful terminal receipt. Preserve
	// ordinary not-found and reverted observations.
	// Iter5222: a missing receipt cannot be confirmed or reverted. Such a
	// contradictory RPC classification must not be silently skipped as pending
	// while the rest of the batch is durably resolved.
	if !c.ReceiptFound && (c.Confirmed || c.Reverted) {
		return errors.New("missing receipt has terminal RPC classification")
	}
	// Iter5224: a reverted execution must have failed receipt status. A
	// successful EVM receipt cannot simultaneously be classified as reverted.
	if c.ReceiptFound && c.Reverted && c.ReceiptStatus == 1 {
		return errors.New("successful EVM receipt classified as reverted")
	}
	if c.ReceiptFound && c.ReceiptStatus > 1 {
		return errors.New("invalid EVM receipt status in fenced batch")
	}
	if c.ReceiptFound && c.ReceiptStatus == 0 && !c.Reverted {
		return errors.New("failed EVM receipt lacks reverted classification")
	}
	if !c.ReceiptFound || !c.Confirmed || c.Reverted || c.Confirmations < minConfirmations {
		return nil
	}
	if c.ReceiptStatus != 1 || c.BlockHash == (common.Hash{}) || c.BlockNumber == 0 ||
		c.BlockNumber > math.MaxInt64 || c.GasUsed < 21000 || c.GasUsed > math.MaxInt64 ||
		c.Confirmations > math.MaxInt64 || c.ReceiptEvidenceHash == (common.Hash{}) {
		return errors.New("invalid terminal canonical receipt in fenced batch")
	}
	return nil
}

// validateBatchObservation1322 binds every durable diagnostic to the exact
// signed attempt in the batch snapshot. This check also applies when the RPC
// reports no receipt: unresolved evidence must never be silently attributed
// to a different transaction or network.
func validateBatchObservation1322(report *SendingRPCInspection, attempt UnresolvedSignedAttempt) error {
	if err := validateRecordedInspection1310(report); err != nil {
		return err
	}
	if report.ClaimID != attempt.ClaimID || report.Evidence.ClaimID != attempt.ClaimID ||
		report.Evidence.UnresolvedAttempt == nil || report.Chain.Hash != attempt.Hash ||
		common.HexToHash(report.Evidence.UnresolvedAttempt.TxHash) != attempt.Hash ||
		report.Evidence.UnresolvedAttempt.TxHash != attempt.Hash.Hex() {
		return errors.New("batch observation does not match signed claim and transaction")
	}
	// Iter1323: require the sender, nonce and chain ID to match the immutable
	// signed batch snapshot, including for unmined/reverted observations.
	ref := report.Evidence.UnresolvedAttempt
	if ref.SenderAddress != attempt.Sender.Hex() || ref.Nonce < 0 ||
		uint64(ref.Nonce) != attempt.Nonce || ref.ChainID != attempt.ChainID ||
		ref.PreparedAt.IsZero() ||
		(attempt.PreparedAt.IsZero() || !ref.PreparedAt.Equal(attempt.PreparedAt)) {
		return errors.New("batch observation does not match signed sender or network")
	}
	return nil
}

// validateResolvedBatchProofs1354 checks the committed state of each payout
// resolved by this batch. It rejects deleted, substituted, duplicate or
// mismatched proofs; it never changes the database or rebroadcasts payments.
// validateResolvedBatchProofs1354 retains the historical one-confirmation
// contract for direct diagnostic callers. Production batch recovery must use
// validateResolvedBatchProofs1372 with its actual finality threshold.
func (s *Store) validateResolvedBatchProofs1354(ctx context.Context, token ReconciliationFence, proofs map[string]int64) error {
	return s.validateResolvedBatchProofs1372(ctx, token, proofs, 1)
}

// Iter1372: finality is part of the durable success contract. The final
// certification must not accept a proof whose recorded confirmation depth
// was reduced after the RPC inspection and before the batch returned.
func (s *Store) validateResolvedBatchProofs1372(ctx context.Context, token ReconciliationFence, proofs map[string]int64, minConfirmations uint64) error {
	if minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return errors.New("invalid final confirmation depth")
	}
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("confirmation proof validation requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return errors.New("invalid confirmation proof fence")
	}
	// Iter1359: inspect all proofs and the operator fence in one SQLite read
	// transaction. Independent SELECTs could otherwise observe different
	// committed generations while another process revokes the lease or
	// changes confirmation evidence between claims.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return fmt.Errorf("confirmation proof lease changed: %w", err)
	}
	// Iter1376: the same persisted RPC observation cannot certify two
	// different claims in a single batch. Reject aliased proof identifiers
	// before issuing any SQL, independently of database constraints.
	proofObservations := make(map[int64]string, len(proofs))
	for claimID, observationID := range proofs {
		if previous, exists := proofObservations[observationID]; exists && previous != claimID {
			return fmt.Errorf("observation %d reused by claims %q and %q", observationID, previous, claimID)
		}
		proofObservations[observationID] = claimID
		if claimID == "" || observationID <= 0 {
			return errors.New("invalid resolved proof identity")
		}
	}
	// Iter1454-1455: the final proof/fence snapshot must reject global
	// ownership ambiguity, not only conflicts involving the claim being
	// certified. A historical duplicate elsewhere in either ledger makes
	// the payout inventory non-authoritative. These are authorization-only
	// checks; diagnostic readers intentionally remain unchanged.
	var conflicting int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions a
		JOIN transactions b ON a.rowid < b.rowid
		WHERE lower(CAST(a.tx_hash AS TEXT))=lower(CAST(b.tx_hash AS TEXT))
		AND CAST(a.request_id AS TEXT)<>CAST(b.request_id AS TEXT)`).Scan(&conflicting); err != nil {
		return fmt.Errorf("inspect historical transfer ownership: %w", err)
	}
	if conflicting != 0 {
		return errors.New("ambiguous historical transfer hash ownership")
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions t
		JOIN signed_transaction_attempts a
		ON lower(CAST(t.tx_hash AS TEXT))=lower(CAST(a.tx_hash AS TEXT))
		WHERE CAST(t.request_id AS TEXT)<>CAST(a.claim_id AS TEXT)`).Scan(&conflicting); err != nil {
		return fmt.Errorf("inspect cross-ledger ownership: %w", err)
	}
	if conflicting != 0 {
		return errors.New("ambiguous historical cross-ledger hash ownership")
	}
	for claimID, observationID := range proofs {
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations p
			JOIN requests r ON r.id=p.claim_id
			JOIN reconciliation_observations o ON o.id=p.observation_id
			WHERE p.claim_id=? AND p.observation_id=? AND r.status='confirmed'
			AND o.claim_id=p.claim_id AND o.tx_hash=p.tx_hash
            -- Iter1366: refuse an ambiguous terminal inventory. EXISTS alone
            -- could certify one valid row while another payout row for the
            -- same request remained pending or had a different hash.
            AND (SELECT COUNT(*) FROM transactions t2 WHERE t2.request_id=p.claim_id)=1
            -- Iter1367: likewise reject multiple signed journal rows for one
            -- claim even when one of them happens to match the proof.
            AND (SELECT COUNT(*) FROM signed_transaction_attempts a2 WHERE a2.claim_id=p.claim_id)=1
            -- Iter1430: a confirmation must not certify a transfer whose
            -- signed EVM identity is also assigned to another claim. Keep
            -- diagnostic readers permissive; only durable authorization
            -- rejects a reused hash or a competing chain/sender/nonce.
            -- Compare storage classes explicitly to avoid SQLite affinity
            -- coercion hiding a conflicting historical row.
            AND NOT EXISTS (
              SELECT 1 FROM signed_transaction_attempts own
              JOIN signed_transaction_attempts other ON other.claim_id!=own.claim_id
              WHERE own.claim_id=p.claim_id
                AND typeof(own.claim_id)='text'
                AND typeof(other.claim_id)='text'
                AND (
                  (typeof(own.tx_hash)='text' AND typeof(other.tx_hash)='text'
                   AND lower(own.tx_hash)=lower(other.tx_hash))
                  OR (typeof(own.chain_id)='integer' AND typeof(other.chain_id)='integer'
                      AND typeof(own.sender_address)='text' AND typeof(other.sender_address)='text'
                      AND typeof(own.nonce)='integer' AND typeof(other.nonce)='integer'
                      AND own.chain_id=other.chain_id
                      AND lower(own.sender_address)=lower(other.sender_address)
                      AND own.nonce=other.nonce)
                ))
            -- Iter1452: an otherwise valid confirmation must not certify a
            -- payout whose EVM hash is attributed to a second claim in the
            -- historical transfer ledger. The preparation-time integrity
            -- gate does not protect legacy or externally damaged evidence
            -- that appears after the transfer was committed. Keep this
            -- authorization check in the proof/fence snapshot, without
            -- changing diagnostic readers.
            AND NOT EXISTS (
              SELECT 1 FROM transactions conflicting
              WHERE CAST(conflicting.request_id AS TEXT)<>p.claim_id
                AND lower(CAST(conflicting.tx_hash AS TEXT))=lower(p.tx_hash))
            -- Iter1453: the transfer and signed journals must agree on the
            -- claim owning the EVM hash. Reject a conflicting historical
            -- signed attempt even if its hash differs only by case.
            AND NOT EXISTS (
              SELECT 1 FROM signed_transaction_attempts conflicting
              WHERE CAST(conflicting.claim_id AS TEXT)<>p.claim_id
                AND lower(CAST(conflicting.tx_hash AS TEXT))=lower(p.tx_hash))
            -- Iter1368: the durable proof must not outlive a mismatched
            -- transaction identity on the request itself.
            AND typeof(r.id)='text' AND typeof(r.status)='text'
            AND EXISTS (SELECT 1 FROM signed_transaction_attempts ai WHERE ai.claim_id=p.claim_id AND typeof(ai.claim_id)='text')
            AND EXISTS (SELECT 1 FROM transactions ti WHERE ti.request_id=p.claim_id AND typeof(ti.request_id)='text')
            -- Iter1361: a confirmed proof must still match the immutable
            -- signed attempt, not only a mutable observation and proof pair.
            AND EXISTS (SELECT 1 FROM signed_transaction_attempts a
              WHERE a.claim_id=p.claim_id AND a.tx_hash=p.tx_hash
              AND typeof(a.resolved_at)='text' AND length(a.resolved_at)>0)
            -- Iter1362: the terminal payout row must agree with the durable
            -- proof; a confirmed request alone cannot certify its transfer.
            AND EXISTS (SELECT 1 FROM transactions t WHERE t.request_id=p.claim_id
              AND t.tx_hash=p.tx_hash AND t.status='confirmed'
              -- Iter1365: SQLite's dynamic affinity must not allow a forged
              -- terminal row with coerced numeric or textual metadata.
              AND typeof(t.tx_hash)='text' AND typeof(t.status)='text'
              AND typeof(t.block_number)='integer' AND typeof(t.gas_used)='integer'
              AND t.block_number=p.block_number AND t.gas_used=p.gas_used)
            -- Iter1356: the original observation must itself prove a successful
            -- receipt; a substituted pending/reverted observation is not proof.
            AND typeof(o.receipt_found)='integer' AND o.receipt_found=1
            AND typeof(o.confirmed)='integer' AND o.confirmed=1
            AND typeof(o.reverted)='integer' AND o.reverted=0
            -- Iter1357: the persisted fence and observation identities must be
            -- structurally sound, not just SQLite-coercible equalities.
            AND typeof(p.claim_id)='text' AND typeof(p.observation_id)='integer'
            AND typeof(p.fence_generation)='integer' AND p.fence_generation>0
            AND typeof(p.fence_owner)='text' AND length(p.fence_owner)>0
            AND typeof(o.claim_id)='text' AND typeof(o.tx_hash)='text'
            AND typeof(o.fence_generation)='integer' AND o.fence_generation>0
            AND typeof(o.fence_owner)='text' AND length(o.fence_owner)>0
            -- Iter1358: a proof must have a durable, non-empty completion
            -- timestamp; empty or non-text audit timestamps are not evidence.
            AND typeof(p.resolved_at)='text' AND length(trim(p.resolved_at))>0
            -- Iter1369: require canonical full-width EVM hashes. SQLite text
            -- equality alone permits identical forged non-hash identifiers.
            AND length(p.tx_hash)=66 AND substr(p.tx_hash,1,2)='0x'
            AND length(p.block_hash)=66 AND substr(p.block_hash,1,2)='0x'
            AND length(o.tx_hash)=66 AND substr(o.tx_hash,1,2)='0x'
            -- Iter1371: length and prefix alone do not establish an EVM hash.
            -- Reject non-hexadecimal characters even when all three persisted
            -- identities agree textually; malformed hashes cannot certify funds.
            AND substr(p.tx_hash,3) NOT GLOB '*[^0-9a-fA-F]*'
            AND substr(p.block_hash,3) NOT GLOB '*[^0-9a-fA-F]*'
            AND substr(o.tx_hash,3) NOT GLOB '*[^0-9a-fA-F]*'
            -- Iter1372: the terminal observation and confirmation must have
            -- the same exact claim and transaction identity as the persisted
            -- payout. A matching proof hash alone is not sufficient when a
            -- second durable observation has been substituted.
            AND typeof(p.tx_hash)='text' AND typeof(p.block_hash)='text'
            AND o.tx_hash=p.tx_hash AND o.claim_id=p.claim_id
            -- Iter1373: a durable confirmation is never authoritative if
            -- its observation belongs to a different operator lease, even
            -- when the same transaction hash was observed by both owners.
            AND o.fence_generation=p.fence_generation
            AND o.fence_owner=p.fence_owner
            -- Iter1374: reject structurally invalid or whitespace-only
            -- claim identifiers and audit owners, not only empty strings.
            AND length(trim(p.claim_id))>0
            AND length(trim(p.fence_owner))>0
            AND length(trim(o.fence_owner))>0
            -- Iter1370: reject missing signed-attempt audit chronology and
            -- terminal rows whose timestamps are not meaningful text.
            AND EXISTS (SELECT 1 FROM signed_transaction_attempts a3
              WHERE a3.claim_id=p.claim_id AND typeof(a3.resolved_at)='text'
              AND length(trim(a3.resolved_at))>0)
            AND EXISTS (SELECT 1 FROM transactions t3
              WHERE t3.request_id=p.claim_id AND typeof(t3.created_at)='text'
              AND length(trim(t3.created_at))>0 AND typeof(t3.updated_at)='text'
              AND length(trim(t3.updated_at))>0)
            -- Iter1364: an observation without an audit timestamp cannot
            -- serve as the recorded source of a terminal confirmation.
            AND typeof(o.observed_at)='text' AND length(trim(o.observed_at))>0
			AND o.fence_generation=p.fence_generation AND o.fence_owner=p.fence_owner
			AND p.fence_generation=? AND p.fence_owner=?
			AND typeof(p.tx_hash)='text' AND typeof(p.block_hash)='text'
			AND typeof(p.block_number)='integer' AND p.block_number>0
			AND typeof(p.gas_used)='integer' AND p.gas_used>=21000
			AND typeof(p.confirmations)='integer' AND p.confirmations>=?
			AND p.block_hash!=? AND p.tx_hash!=?`, claimID, observationID, token.Generation, token.Owner, minConfirmations, (common.Hash{}).Hex(), (common.Hash{}).Hex()).Scan(&n); err != nil {
			return err
		}
		if n != 1 {
			return fmt.Errorf("missing or inconsistent committed confirmation for claim %q", claimID)
		}
		// Iter1380: non-empty SQLite TEXT is not necessarily a timestamp.
		// Reject malformed audit chronology before reporting a durable payout;
		// all reads remain inside the same proof/fence snapshot transaction.
		var resolvedAt, observedAt, signedResolvedAt, createdAt, updatedAt, preparedAt string
		if err := tx.QueryRowContext(ctx, `SELECT p.resolved_at,o.observed_at,a.resolved_at,t.created_at,t.updated_at,a.prepared_at
			FROM reconciliation_confirmations p
			JOIN reconciliation_observations o ON o.id=p.observation_id
			JOIN signed_transaction_attempts a ON a.claim_id=p.claim_id
			JOIN transactions t ON t.request_id=p.claim_id
			WHERE p.claim_id=? AND p.observation_id=?`, claimID, observationID).
			Scan(&resolvedAt, &observedAt, &signedResolvedAt, &createdAt, &updatedAt, &preparedAt); err != nil {
			return fmt.Errorf("confirmation audit chronology for claim %q: %w", claimID, err)
		}
		var auditTimes [5]time.Time
		for i, timestamp := range []string{resolvedAt, observedAt, signedResolvedAt, createdAt, updatedAt} {
			parsed, err := time.Parse(time.RFC3339Nano, timestamp)
			if err != nil || parsed.IsZero() {
				return fmt.Errorf("invalid confirmation audit timestamp for claim %q", claimID)
			}
			auditTimes[i] = parsed
		}
		// Iter1381: audit rows must preserve their causal order. An earlier
		// resolution than its RPC observation, or an update predating creation,
		// cannot be used to certify a completed transfer.
		// Iter1393: preparation of the signed EVM payload must precede the
		// observation that claims to have inspected it. The proof reader checks
		// this too, but a batch certificate must independently enforce it.
		preparedTime, preparedErr := time.Parse(time.RFC3339Nano, preparedAt)
		if preparedErr != nil || preparedTime.IsZero() || preparedTime.After(auditTimes[1]) {
			return fmt.Errorf("invalid signed preparation chronology for claim %q", claimID)
		}
		// Iter1392: the historical reader already rejects future-dated audit
		// rows, but the batch completion path must enforce the same invariant.
		// Use one reference instant per batch certification so a writer cannot
		// fabricate a future completion or observation timestamp.
		certificationNow := time.Now().UTC()
		for _, auditTime := range append(auditTimes[:], preparedTime) {
			if auditTime.After(certificationNow) {
				return fmt.Errorf("future-dated confirmation audit for claim %q", claimID)
			}
		}
		if auditTimes[0].Before(auditTimes[1]) || auditTimes[2].Before(auditTimes[1]) || auditTimes[4].Before(auditTimes[3]) {
			return fmt.Errorf("inconsistent confirmation audit chronology for claim %q", claimID)
		}
	}
	// Iter1360: the read transaction may span many claims. A lease that
	// expires during proof inspection cannot authorize a successful return.
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return fmt.Errorf("confirmation proof lease expired during inspection: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Iter2411: a read-only proof transaction is not itself a durable
	// authorization grant. Its commit may finish after the caller cancelled
	// or after the published operator token expired. Never report successful
	// certification across either boundary, even if SQLite committed the
	// read transaction without an error.
	if err := tx.Commit(); err != nil {
		return err
	}
	return validateProofReadCompletion2411(ctx, token, time.Now().UTC())
}

// validateProofReadCompletion2411 is deliberately independent of SQLite:
// the caller has already validated the fence within the proof snapshot.
// A post-commit check can only reject stale authority, never authorize a
// payout or replace the writer-side transactional fence validation.
func validateProofReadCompletion2411(ctx context.Context, token ReconciliationFence, now time.Time) error {
	if ctx == nil {
		return errors.New("confirmation proof completion requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if token.ExpiresAt.IsZero() || !token.ExpiresAt.After(now) {
		return errors.New("confirmation proof fence expired after read")
	}
	return nil
}

// validateRecoverySnapshotIdentity2629 is a pure pre-RPC authorization gate.
// It intentionally does not change the historical journal reader contract.
func validateRecoverySnapshotIdentity2629(attempts []UnresolvedSignedAttempt) error {
	claims := make(map[string]struct{}, len(attempts))
	hashes := make(map[common.Hash]string, len(attempts))
	// Iter5249: reject duplicated signed payloads before the first RPC or
	// diagnostic observation, not only in the final journal barrier.
	envelopes := make(map[string]string, len(attempts))
	type nonceIdentity struct {
		chain  int64
		sender common.Address
		nonce  uint64
	}
	nonces := make(map[nonceIdentity]string, len(attempts))
	for _, attempt := range attempts {
		if !validReconciliationClaimIdentity3386(attempt.ClaimID) {
			return errors.New("invalid claim identity in signed journal")
		}
		if _, exists := claims[attempt.ClaimID]; exists {
			return fmt.Errorf("duplicate signed journal claim %q", attempt.ClaimID)
		}
		claims[attempt.ClaimID] = struct{}{}
		if attempt.Hash == (common.Hash{}) {
			return fmt.Errorf("empty signed transaction hash for claim %q", attempt.ClaimID)
		}
		if owner, exists := hashes[attempt.Hash]; exists {
			return fmt.Errorf("duplicate signed transaction hash for claims %q and %q", owner, attempt.ClaimID)
		}
		hashes[attempt.Hash] = attempt.ClaimID
		if len(attempt.Signed) > 0 {
			key := string(attempt.Signed)
			if owner, exists := envelopes[key]; exists {
				return fmt.Errorf("duplicate signed transaction envelope for claims %q and %q", owner, attempt.ClaimID)
			}
			envelopes[key] = attempt.ClaimID
		}
		if attempt.ChainID <= 0 || attempt.Sender == (common.Address{}) {
			return fmt.Errorf("invalid signed sender or chain for claim %q", attempt.ClaimID)
		}
		identity := nonceIdentity{attempt.ChainID, attempt.Sender, attempt.Nonce}
		if owner, exists := nonces[identity]; exists {
			return fmt.Errorf("duplicate signed nonce for claims %q and %q", owner, attempt.ClaimID)
		}
		nonces[identity] = attempt.ClaimID
	}
	return nil
}
