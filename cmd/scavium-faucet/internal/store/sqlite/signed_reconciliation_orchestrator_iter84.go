package sqlite

import (
	"context"
	"fmt"

	"github.com/ethereum/go-ethereum/common"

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
	if client == nil || minConfirmations == 0 {
		return summary, fmt.Errorf("reconciliation requires an RPC client and positive confirmation threshold")
	}
	// A client without canonical-header support cannot safely authorize
	// permanent claim resolution, even when a receipt looks confirmed.
	if _, ok := client.(chain.CanonicalHeaderClient); !ok {
		return summary, fmt.Errorf("reconciliation requires canonical block header verification")
	}
	reports, err := s.InspectUnresolvedSignedTransactions(ctx, client, minConfirmations)
	if err != nil {
		return summary, fmt.Errorf("inspect durable signed attempts: %w", err)
	}
	summary.Inspected = len(reports)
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
		if rechecked.Hash != report.Inspection.Hash || !rechecked.ReceiptFound || !rechecked.Confirmed || rechecked.Reverted || rechecked.BlockNumber != report.Inspection.BlockNumber || rechecked.BlockHash == (common.Hash{}) || rechecked.BlockHash != report.Inspection.BlockHash || rechecked.Confirmations < minConfirmations {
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
	var matched *chain.DurableAttemptRecord
	for _, r := range records {
		if r.ClaimID != claimID {
			continue
		}
		if matched != nil {
			return chain.SignedAttemptInspection{}, fmt.Errorf("duplicate journal attempts for claim %q", claimID)
		}
		matched = &chain.DurableAttemptRecord{ClaimID: r.ClaimID, Hash: r.Hash, Signed: r.Signed, Nonce: r.Nonce, Sender: r.Sender, ChainID: r.ChainID}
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
