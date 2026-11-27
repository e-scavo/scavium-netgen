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
	for _, report := range reports {
		if err := ctx.Err(); err != nil {
			summary.Unresolved = summary.Inspected - summary.Resolved
			return summary, err
		}
		if report.Err != nil {
			summary.Unresolved = summary.Inspected - summary.Resolved
			return summary, fmt.Errorf("inspect signed attempt %q: %w", report.ClaimID, report.Err)
		}
		if !report.Inspection.ReceiptFound || !report.Inspection.Confirmed || report.Inspection.Reverted || report.Inspection.Confirmations < minConfirmations {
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
		if rechecked.Hash != report.Inspection.Hash || !rechecked.ReceiptFound || !rechecked.Confirmed || rechecked.Reverted || rechecked.BlockNumber != report.Inspection.BlockNumber || rechecked.BlockHash == (common.Hash{}) || rechecked.BlockHash != report.Inspection.BlockHash || rechecked.GasUsed != report.Inspection.GasUsed || rechecked.ReceiptEvidenceHash == (common.Hash{}) || rechecked.ReceiptEvidenceHash != report.Inspection.ReceiptEvidenceHash || rechecked.ReceiptStatus != report.Inspection.ReceiptStatus || rechecked.Confirmations < minConfirmations {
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

// reinspectSignedAttempt reloads journal metadata rather than trusting a
// previous snapshot. It must find exactly one unresolved attempt for this claim.
func (s *Store) reinspectSignedAttempt(ctx context.Context, client chain.ChainClient, claimID string, confirmations uint64) (chain.SignedAttemptInspection, error) {
	records, err := s.ListUnresolvedSignedAttempts(ctx)
	if err != nil {
		return chain.SignedAttemptInspection{}, err
	}
	// Iter730: reject cancellation after SQLite returns, before interpreting
	// any returned rows. A canceled read cannot authorize a later commit.
	if err := ctx.Err(); err != nil {
		return chain.SignedAttemptInspection{}, err
	}
	// Iter724-726: revalidate the entire fresh journal snapshot before
	// trusting a single claim. A conflicting claim/hash/nonce inserted after
	// the first pass must not be hidden by the single-claim filter below.
	identities := make([]chain.DurableAttemptRecord, 0, len(records))
	for _, r := range records {
		if err := ctx.Err(); err != nil {
			return chain.SignedAttemptInspection{}, err
		}
		// Reject oversized source-owned bytes before copying them. A corrupted
		// durable journal must fail closed without unbounded allocations.
		if len(r.Signed) > 128*1024 {
			return chain.SignedAttemptInspection{}, fmt.Errorf("precommit journal signed envelope too large for claim %q", r.ClaimID)
		}
		identities = append(identities, chain.DurableAttemptRecord{
			ClaimID: r.ClaimID, Hash: r.Hash, Nonce: r.Nonce, Signed: append([]byte(nil), r.Signed...),
			Sender: r.Sender, ChainID: r.ChainID,
		})
	}
	if err := chain.ValidateJournalEnvelopes729(ctx, identities); err != nil {
		return chain.SignedAttemptInspection{}, fmt.Errorf("precommit journal integrity failure: %w", err)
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
		if inspection.Reverted && (inspection.Confirmed || !inspection.ReceiptFound || inspection.ReceiptStatus != types.ReceiptStatusFailed) {
			return fmt.Errorf("reconciliation claim %q has contradictory reverted receipt evidence", report.ClaimID)
		}
		if !inspection.ReceiptFound || !inspection.Confirmed || inspection.Reverted || inspection.Confirmations < minConfirmations {
			continue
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
