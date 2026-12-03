package sqlite

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// SendingRPCInspection combines durable evidence and read-only RPC observations.
// It is diagnostic, not an authorization to release, requeue or rebroadcast.
type SendingRPCInspection struct {
	ClaimID  string
	Evidence SendingRecoveryEvidence
	Chain    chain.SignedAttemptInspection
}

// InspectUnresolvedSendingOnChain performs a fail-closed preflight, loads the
// signed bytes and checks their cryptographic identity before reading RPC.
// Neither SQLite nor the blockchain is mutated. The two SQLite snapshots and
// RPC result are not atomic with respect to each other; consumers MUST NOT
// use this report to authorize a payout state transition.
func (s *Store) InspectUnresolvedSendingOnChain(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64) (*SendingRPCInspection, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("reconciliation RPC inspection requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("reconciliation RPC inspection requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if nilChainClient328(client) || claimID == "" || strings.TrimSpace(claimID) != claimID || minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return nil, errors.New("invalid reconciliation RPC configuration")
	}
	inventory, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil {
		return nil, fmt.Errorf("inspect sending inventory: %w", err)
	}
	if len(inventory) != 1 || inventory[0].ClaimID != claimID || inventory[0].Classification != SendingUnresolvedJournal || inventory[0].UnresolvedSignedAttemptCount != 1 || inventory[0].UnresolvedAttempt == nil {
		return nil, errors.New("claim has no unique unresolved sending journal")
	}
	snapshot, err := s.LoadUnresolvedSendingPayout(ctx, claimID)
	if err != nil {
		return nil, fmt.Errorf("load signed payout: %w", err)
	}
	ref := inventory[0].UnresolvedAttempt
	if snapshot.Identity.TxHash != ref.TxHash || snapshot.Identity.SenderAddress != ref.SenderAddress || snapshot.Identity.Nonce != ref.Nonce || snapshot.Identity.ChainID != ref.ChainID || !snapshot.PreparedAt.Equal(ref.PreparedAt) {
		return nil, errors.New("sending journal changed between inspection snapshots")
	}
	// Canonical header verification is mandatory here. The lower-level chain
	// inspector permits simpler clients for historical compatibility, but a
	// recovery diagnostic must not mistake an orphaned receipt for finality.
	if canonical, ok := client.(chain.CanonicalHeaderClient); !ok || nilReconciliationClient806(canonical) {
		return nil, errors.New("reconciliation RPC client lacks canonical header verification")
	}
	rpcChainIDBefore, err := client.ChainID(ctx)
	// Preserve cancellation as the causal error even when the provider
	// returns a misleading chain identity or an unrelated RPC error.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, fmt.Errorf("reconciliation RPC chain ID lookup failed before inspection: %w", err)
	}
	if rpcChainIDBefore == nil || rpcChainIDBefore.Cmp(big.NewInt(snapshot.Identity.ChainID)) != 0 {
		return nil, errors.New("reconciliation RPC chain ID mismatch before inspection")
	}
	result, err := chain.InspectPersistedPayout(ctx, client, snapshot.Identity, snapshot.SignedTx, minConfirmations)
	// A provider may ignore cancellation and return an unrelated RPC failure.
	// Preserve the caller cancellation before interpreting any chain result.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, fmt.Errorf("inspect persisted payout on chain: %w", err)
	}
	rpcChainIDAfter, err := client.ChainID(ctx)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, fmt.Errorf("reconciliation RPC chain ID lookup failed during inspection: %w", err)
	}
	if rpcChainIDAfter == nil || rpcChainIDAfter.Cmp(rpcChainIDBefore) != 0 {
		return nil, errors.New("reconciliation RPC chain ID changed during inspection")
	}
	// The RPC call can take arbitrarily long. Re-read durable evidence after
	// the network round trip, and reject a report if its backing journal changed.
	// This is a diagnostic stability check, NOT a cross-system transaction or
	// permission to transition a claim.
	afterInventory, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil {
		return nil, fmt.Errorf("recheck sending inventory: %w", err)
	}
	if len(afterInventory) != 1 || afterInventory[0].ClaimID != claimID || afterInventory[0].Classification != SendingUnresolvedJournal || afterInventory[0].UnresolvedSignedAttemptCount != 1 || afterInventory[0].UnresolvedAttempt == nil {
		return nil, errors.New("sending inventory changed during RPC inspection")
	}
	after, err := s.LoadUnresolvedSendingPayout(ctx, claimID)
	if err != nil {
		return nil, fmt.Errorf("recheck signed payout: %w", err)
	}
	if after.Identity != snapshot.Identity || !after.PreparedAt.Equal(snapshot.PreparedAt) || !bytes.Equal(after.SignedTx, snapshot.SignedTx) || !afterInventory[0].UpdatedAt.Equal(inventory[0].UpdatedAt) || afterInventory[0].SignedAttemptCount != inventory[0].SignedAttemptCount || *afterInventory[0].UnresolvedAttempt != *inventory[0].UnresolvedAttempt {
		return nil, errors.New("signed payout evidence changed during RPC inspection")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Iter1348: this exported diagnostic API must enforce the same receipt
	// consistency contract as the fenced persistence entrypoint. A caller may
	// inspect without recording; malformed RPC evidence is never a valid report.
	report := &SendingRPCInspection{ClaimID: claimID, Evidence: inventory[0], Chain: result}
	if err := validateInspectionBoundary1348(report, snapshot.Identity.TxHash); err != nil {
		return nil, err
	}
	return report, nil
}

// validateInspectionBoundary1348 is shared by the exported diagnostic boundary
// and adversarial tests. Neither a contradictory receipt nor an unrelated
// transaction hash can escape as an apparently canonical inspection.
func validateInspectionBoundary1348(report *SendingRPCInspection, expectedHash string) error {
	if err := validateRecordedInspection1310(report); err != nil {
		return fmt.Errorf("invalid canonical RPC inspection: %w", err)
	}
	if expectedHash == "" || report.Chain.Hash.Hex() != expectedHash {
		return errors.New("canonical RPC inspection transaction hash mismatch")
	}
	// Iter1350: a successful report must bind its outer claim to the exact
	// durable inventory claim, not merely to an arbitrary signed transaction.
	if report.ClaimID == "" || report.Evidence.ClaimID != report.ClaimID ||
		report.Evidence.UnresolvedAttempt == nil ||
		report.Evidence.UnresolvedAttempt.TxHash != expectedHash {
		return errors.New("canonical RPC inspection journal identity mismatch")
	}
	return nil
}
