package sqlite

import (
	"context"
	"fmt"
	"math"
	"reflect"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// SignedReconciliationSummary describes one conservative reconciliation pass.
// Unresolved includes missing receipts, insufficient confirmations, reverted
// transactions and inspection errors. None of these permit retransmission.
type SignedReconciliationSummary struct {
	Inspected  int
	Resolved   int
	Unresolved int
}

// ReconcileConfirmedSignedTransactions inspects durable signed attempts and
// atomically resolves only successfully mined, sufficiently confirmed payouts.
// It never rebroadcasts a transaction, retries a claim or clears uncertain
// evidence. A partial pass returns an error and preserves all unresolved rows.
func (s *Store) ReconcileConfirmedSignedTransactions(ctx context.Context, client chain.ChainClient, minConfirmations uint64) (SignedReconciliationSummary, error) {
	var summary SignedReconciliationSummary
	// Iter753: reject nil store before the first journal read.
	if s == nil || s.db == nil {
		return summary, fmt.Errorf("reconciliation requires sqlite store")
	}
	if ctx == nil {
		return summary, fmt.Errorf("reconciliation requires a context")
	}
	if err := ctx.Err(); err != nil {
		return summary, err
	}
	if nilReconciliationClient806(client) || minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return summary, fmt.Errorf("reconciliation requires an RPC client and positive confirmation threshold")
	}
	// A client without canonical-header support cannot safely authorize
	// permanent claim resolution, even when a receipt looks confirmed.
	if canonical, ok := client.(chain.CanonicalHeaderClient); !ok || nilReconciliationClient806(canonical) {
		return summary, fmt.Errorf("reconciliation requires canonical block header verification")
	}
	reports, err := s.InspectUnresolvedSignedTransactions(ctx, client, minConfirmations)
	if err != nil {
		return summary, fmt.Errorf("inspect durable signed attempts: %w", err)
	}
	summary.Inspected = len(reports)
	if err := validateReconciliationReports2620(reports, minConfirmations); err != nil {
		summary.Unresolved = summary.Inspected
		return summary, err
	}
	// Iter5192: validate every initially eligible receipt against a fresh
	// journal snapshot and RPC read before the first durable resolution.
	// This is an early failure barrier, not a substitute for the per-commit
	// reinspection below: a reorg can still happen after this barrier.
	// In particular, do not preflight pending/reverted attempts as if they
	// were settlement candidates.
	// Iter5196: freeze and validate the full unresolved journal only once for
	// the batch barrier. The previous per-candidate scan was quadratic in the
	// number of signed attempts. The later per-commit path intentionally still
	// reloads the journal, so this optimization does not weaken stale-write
	// detection or the post-barrier reorganization fence.
	if err := s.preflightReinspectBatch5196(ctx, client, reports, minConfirmations); err != nil {
		summary.Unresolved = summary.Inspected
		return summary, err
	}
	for _, report := range reports {
		if err := ctx.Err(); err != nil {
			summary.Unresolved = summary.Inspected - summary.Resolved
			return summary, err
		}
		if report.Err != nil {
			summary.Unresolved = summary.Inspected - summary.Resolved
			return summary, fmt.Errorf("inspect signed attempt %q: %w", report.ClaimID, report.Err)
		}
		if !eligibleReconciliationReceipt5192(report.Inspection, minConfirmations) {
			summary.Unresolved++
			continue
		}
		// Reinspect immediately before the SQLite commit. The initial pass may
		// take time when many claims are pending; its receipt can become stale
		// after a chain reorganization. A second independent RPC read must
		// still identify the same canonical, sufficiently confirmed receipt.
		rechecked, err := s.reinspectSignedAttempt(ctx, client, report.ClaimID, minConfirmations)
		if err != nil {
			summary.Unresolved = summary.Inspected - summary.Resolved
			return summary, fmt.Errorf("revalidate signed attempt %q: %w", report.ClaimID, err)
		}
		// Iter721: reinspection must preserve the full terminal receipt identity,
		// not merely its transaction and block hashes. A changed gas usage or
		// receipt status is inconsistent RPC evidence and must not be committed.
		if !validRecheckedTerminalEvidence5184(report.Inspection, rechecked, minConfirmations) {
			summary.Unresolved = summary.Inspected - summary.Resolved
			return summary, fmt.Errorf("signed attempt %q changed or lost confirmation before commit", report.ClaimID)
		}
		if err := s.ResolveConfirmedSignedAttempt(ctx, report.ClaimID, rechecked); err != nil {
			summary.Unresolved = summary.Inspected - summary.Resolved
			return summary, fmt.Errorf("resolve signed attempt %q: %w", report.ClaimID, err)
		}
		summary.Resolved++
	}
	return summary, nil
}

// preflightReinspectBatch5196 checks every eligible candidate against one
// validated journal snapshot. It deliberately does not resolve any attempt:
// failures anywhere in the barrier leave the complete batch unresolved.
func (s *Store) preflightReinspectBatch5196(ctx context.Context, client chain.ChainClient, reports []chain.SignedAttemptReport, confirmations uint64) error {
	candidates := 0
	for _, report := range reports {
		if eligibleReconciliationReceipt5192(report.Inspection, confirmations) {
			candidates++
		}
	}
	if candidates == 0 {
		return ctx.Err()
	}
	frozen, err := s.validatedReconciliationJournal5199(ctx, "preflight")
	if err != nil {
		return err
	}
	byClaim := make(map[string]*chain.DurableAttemptRecord, len(frozen))
	for i := range frozen {
		if _, exists := byClaim[frozen[i].ClaimID]; exists {
			return fmt.Errorf("preflight duplicate journal attempts for claim %q", frozen[i].ClaimID)
		}
		byClaim[frozen[i].ClaimID] = &frozen[i]
	}
	for _, report := range reports {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !eligibleReconciliationReceipt5192(report.Inspection, confirmations) {
			continue
		}
		record := byClaim[report.ClaimID]
		if record == nil || record.Hash == (common.Hash{}) {
			return fmt.Errorf("preflight journal attempt no longer unresolved for claim %q", report.ClaimID)
		}
		rechecked, err := chain.InspectJournal(ctx, singleAttemptSource89{attempt: *record}, client, confirmations)
		if err != nil {
			return fmt.Errorf("preflight revalidate signed attempt %q: %w", report.ClaimID, err)
		}
		if len(rechecked) != 1 {
			return fmt.Errorf("preflight revalidate signed attempt %q: unexpected inspection count", report.ClaimID)
		}
		if rechecked[0].Err != nil {
			return fmt.Errorf("preflight revalidate signed attempt %q: %w", report.ClaimID, rechecked[0].Err)
		}
		if !validRecheckedTerminalEvidence5184(report.Inspection, rechecked[0].Inspection, confirmations) {
			return fmt.Errorf("signed attempt %q changed or lost confirmation during preflight", report.ClaimID)
		}
	}
	return nil
}

// validatedReconciliationJournal5199 is the shared fail-closed journal boundary
// for both the batch barrier and the final precommit RPC inspection. Keep the
// size limit, cancellation checks, byte ownership, and envelope validation in
// one place: diverging rules could let an invalid journal pass one boundary.
// A new snapshot is loaded on every invocation; this never caches evidence
// across a durable commit or replaces the per-commit stale-write fence.
func (s *Store) validatedReconciliationJournal5199(ctx context.Context, stage string) ([]chain.DurableAttemptRecord, error) {
	records, err := s.ListUnresolvedSignedAttempts(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s load signed journal: %w", stage, err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	identities := make([]chain.DurableAttemptRecord, 0, len(records))
	for _, r := range records {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(r.Signed) > 128*1024 {
			return nil, fmt.Errorf("%s journal signed envelope too large for claim %q", stage, r.ClaimID)
		}
		identities = append(identities, chain.DurableAttemptRecord{
			ClaimID: r.ClaimID, Hash: r.Hash, Nonce: r.Nonce,
			Signed: append([]byte(nil), r.Signed...), Sender: r.Sender, ChainID: r.ChainID,
		})
	}
	if err := chain.ValidateJournalEnvelopes729(ctx, identities); err != nil {
		return nil, fmt.Errorf("%s journal integrity failure: %w", stage, err)
	}
	return identities, nil
}

// reinspectSignedAttempt reloads journal metadata rather than trusting a
// previous snapshot. It must find exactly one unresolved attempt for this claim.
func (s *Store) reinspectSignedAttempt(ctx context.Context, client chain.ChainClient, claimID string, confirmations uint64) (chain.SignedAttemptInspection, error) {
	identities, err := s.validatedReconciliationJournal5199(ctx, "precommit")
	if err != nil {
		return chain.SignedAttemptInspection{}, err
	}
	// Iter731: use the validated, frozen envelopes for the selected claim.
	// Never switch back to the source-owned buffers after preflight: a
	// concurrent mutation could otherwise replace the evidence sent to RPC.
	var matched *chain.DurableAttemptRecord
	for i := range identities {
		if err := ctx.Err(); err != nil {
			return chain.SignedAttemptInspection{}, err
		}
		if identities[i].ClaimID != claimID {
			continue
		}
		if matched != nil {
			return chain.SignedAttemptInspection{}, fmt.Errorf("duplicate journal attempts for claim %q", claimID)
		}
		matched = &identities[i]
	}
	if matched == nil || matched.Hash == (common.Hash{}) {
		return chain.SignedAttemptInspection{}, fmt.Errorf("journal attempt no longer unresolved for claim %q", claimID)
	}
	reports, err := chain.InspectJournal(ctx, singleAttemptSource89{attempt: *matched}, client, confirmations)
	if err != nil {
		return chain.SignedAttemptInspection{}, err
	}
	if len(reports) != 1 || reports[0].Err != nil {
		if len(reports) == 1 && reports[0].Err != nil {
			return chain.SignedAttemptInspection{}, reports[0].Err
		}
		return chain.SignedAttemptInspection{}, fmt.Errorf("unexpected journal inspection count")
	}
	return reports[0].Inspection, nil
}

type singleAttemptSource89 struct{ attempt chain.DurableAttemptRecord }

func (s singleAttemptSource89) ListUnresolvedSignedAttempts(context.Context) ([]chain.DurableAttemptRecord, error) {
	return []chain.DurableAttemptRecord{s.attempt}, nil
}

// nilReconciliationClient806 rejects typed-nil RPC implementations at the
// reconciliation boundary, including canonical-header interfaces.
func nilReconciliationClient806(value any) bool {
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

// validateReconciliationReports2620 rejects terminal evidence that cannot
// possibly pass the later canonical reinspection. Checking the entire initial
// snapshot before the first SQLite resolution prevents an invalid later
// receipt from causing an avoidable partially committed reconciliation pass.
// Missing or nonfinal receipts remain unresolved, never eligible for retry.
func validateReconciliationReports2620(reports []chain.SignedAttemptReport, minConfirmations uint64) error {
	if err := validateUniqueReconciliationReports2616(reports); err != nil {
		return err
	}
	for _, report := range reports {
		// Iter5188: a later RPC inspection error must not be discovered only
		// after earlier claims have been committed. Fail the complete initial
		// snapshot before the first durable resolution, regardless of order.
		if report.Err != nil {
			return fmt.Errorf("reconciliation claim %q inspection failed: %w", report.ClaimID, report.Err)
		}
		inspection := report.Inspection
		// Iter2624: an RPC provider may return a receipt status outside the
		// EVM success/failure domain. Even for a nonfinal receipt, that is
		// malformed evidence, not a legitimate pending transaction. Reject
		// the entire batch before any earlier claim is durably resolved.
		if inspection.ReceiptFound && inspection.ReceiptStatus != types.ReceiptStatusSuccessful && inspection.ReceiptStatus != types.ReceiptStatusFailed {
			return fmt.Errorf("reconciliation claim %q has invalid receipt status %d", report.ClaimID, inspection.ReceiptStatus)
		}
		// Iter2622: contradictory terminal flags/status cannot represent a
		// canonical receipt. Reject the entire batch, regardless of ordering,
		// rather than treating impossible evidence as merely pending.
		if inspection.Confirmed && (inspection.Reverted || !inspection.ReceiptFound || inspection.ReceiptStatus != types.ReceiptStatusSuccessful) {
			return fmt.Errorf("reconciliation claim %q has contradictory successful receipt evidence", report.ClaimID)
		}
		// Iter5190: a mined failed receipt is terminally reverted, never pending.
		// Reject contradictory flags across the entire snapshot before any
		// earlier successful receipt can be durably committed.
		if inspection.ReceiptFound && inspection.ReceiptStatus == types.ReceiptStatusFailed && !inspection.Reverted {
			return fmt.Errorf("reconciliation claim %q has failed receipt without reverted state", report.ClaimID)
		}
		if inspection.Reverted && (inspection.Confirmed || !inspection.ReceiptFound || inspection.ReceiptStatus != types.ReceiptStatusFailed) {
			return fmt.Errorf("reconciliation claim %q has contradictory reverted receipt evidence", report.ClaimID)
		}
		if !inspection.ReceiptFound || !inspection.Confirmed || inspection.Reverted || inspection.Confirmations < minConfirmations {
			continue
		}
		// Iter5179: a malformed *later* terminal report must never let an
		// earlier report commit before the direct resolver rejects it.
		// Keep the preflight numeric domain aligned with the durable SQLite
		// transition; a pending/nonfinal receipt is not a terminal proof.
		if inspection.BlockNumber == 0 || inspection.BlockNumber > math.MaxInt64 || inspection.GasUsed < 21000 || inspection.GasUsed > math.MaxInt64 || inspection.Confirmations > math.MaxInt64 {
			return fmt.Errorf("reconciliation claim %q has invalid terminal receipt numeric evidence", report.ClaimID)
		}
		if inspection.Hash == (common.Hash{}) || inspection.BlockHash == (common.Hash{}) || inspection.ReceiptEvidenceHash == (common.Hash{}) {
			return fmt.Errorf("reconciliation claim %q has incomplete terminal receipt identity", report.ClaimID)
		}
	}
	return nil
}

// validateUniqueReconciliationReports2616 is a pre-commit integrity gate.
// If a corrupted or inconsistent snapshot contains repeated claim IDs, fail
// before resolving even the first row; partial confirmation would otherwise
// make recovery dependent on the ordering of the malformed snapshot.
func validateUniqueReconciliationReports2616(reports []chain.SignedAttemptReport) error {
	seen := make(map[string]struct{}, len(reports))
	seenHashes := make(map[common.Hash]string, len(reports))
	for _, report := range reports {
		if !validReconciliationClaimIdentity3386(report.ClaimID) {
			return fmt.Errorf("reconciliation inspection has invalid claim identity")
		}
		if _, ok := seen[report.ClaimID]; ok {
			return fmt.Errorf("reconciliation inspection duplicates claim %q", report.ClaimID)
		}
		seen[report.ClaimID] = struct{}{}
		// Iter2619: a transaction hash must not authorize settlement of two
		// different claims in one snapshot. Reject the entire snapshot before
		// the first commit; zero hashes represent unresolved/missing evidence.
		if hash := report.Inspection.Hash; hash != (common.Hash{}) {
			if prior, exists := seenHashes[hash]; exists {
				return fmt.Errorf("reconciliation inspection reuses transaction %s for claims %q and %q", hash.Hex(), prior, report.ClaimID)
			}
			seenHashes[hash] = report.ClaimID
		}
		// Iter2617: an inspection error in a later report must be detected
		// before committing an earlier report. Otherwise the result depends
		// on iteration order and the operator receives a partially committed
		// batch despite already having inconsistent RPC evidence.
		if report.Err != nil {
			return fmt.Errorf("reconciliation inspection for claim %q failed: %w", report.ClaimID, report.Err)
		}
	}
	return nil
}

// eligibleReconciliationReceipt5192 keeps the initial batch barrier and the
// per-claim commit loop on exactly the same eligibility contract.
func eligibleReconciliationReceipt5192(i chain.SignedAttemptInspection, minConfirmations uint64) bool {
	return i.ReceiptFound && i.Confirmed && !i.Reverted && i.ReceiptStatus == types.ReceiptStatusSuccessful && i.ReceiptEvidenceHash != (common.Hash{}) && i.Confirmations >= minConfirmations
}
