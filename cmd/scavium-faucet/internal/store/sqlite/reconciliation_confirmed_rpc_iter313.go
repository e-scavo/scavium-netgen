package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// InspectRecordAndResolveConfirmedFenced is an opt-in recovery operation.
// It never broadcasts, requeues or releases a nonce. It requires two canonical
// RPC inspections of the same persisted signed attempt. A successful receipt
// with insufficient finality, a reorg, or an RPC failure fails closed.
// SQLite fencing serializes local writers; it cannot make a remote chain
// inspection atomic with a database commit. Operators must configure a
// conservative finality threshold and monitor chain reorganizations.
func (s *Store) InspectRecordAndResolveConfirmedFenced(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64, token ReconciliationFence) error {
	// Iter807: validate the operator boundary before opening SQLite or RPC.
	if s == nil || s.db == nil {
		return errors.New("fenced RPC recovery requires sqlite store")
	}
	if ctx == nil {
		return errors.New("fenced RPC recovery requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if nilChainClient328(client) || claimID == "" || minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return errors.New("invalid fenced RPC recovery input")
	}
	// This records only diagnostic evidence and revalidates the fence and
	// journal under a SQLite writer transaction.
	observed, observationID, err := s.inspectAndRecordSendingObservationWithID(ctx, client, claimID, minConfirmations, token)
	if err != nil {
		return fmt.Errorf("record fenced RPC evidence: %w", err)
	}
	return s.resolveRecordedConfirmedInspection322(ctx, client, claimID, minConfirmations, token, observed, observationID)
}

// resolveRecordedConfirmedInspection322 consumes exactly the observation
// already committed by this operation. Batch callers must not record it twice.
func (s *Store) resolveRecordedConfirmedInspection322(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64, token ReconciliationFence, observed *SendingRPCInspection, observationID int64) error {
	// Reject invalid internal invocations before dereferencing the context or
	// issuing a second RPC read. A canceled recovery cannot authorize commit.
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("recorded signed payout resolution requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if nilChainClient328(client) || observed == nil || observationID <= 0 || observed.ClaimID != claimID || minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return errors.New("invalid recorded signed payout observation")
	}
	if !observed.Chain.ReceiptFound || !observed.Chain.Confirmed || observed.Chain.Reverted || observed.Chain.Confirmations < minConfirmations {
		return errors.New("signed payout has no final successful receipt")
	}
	// Do not trust a historical observation as current chain authority.
	// Recheck canonicality, chain ID and signed identity just before commit.
	fresh, err := s.InspectUnresolvedSendingOnChain(ctx, client, claimID, minConfirmations)
	if err != nil {
		return fmt.Errorf("recheck canonical signed payout: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	a, b := observed.Chain, fresh.Chain
	if !b.ReceiptFound || !b.Confirmed || b.Reverted || b.Confirmations < minConfirmations ||
		a.Hash != b.Hash || a.BlockHash != b.BlockHash || a.BlockNumber != b.BlockNumber || a.GasUsed != b.GasUsed ||
		a.ReceiptStatus != b.ReceiptStatus || a.ReceiptEvidenceHash == (common.Hash{}) ||
		b.ReceiptEvidenceHash == (common.Hash{}) || a.ReceiptEvidenceHash != b.ReceiptEvidenceHash {
		return errors.New("canonical receipt changed between RPC inspections")
	}
	// Resolve only the observation created by THIS invocation. A concurrent
	// observation must supersede it rather than being silently adopted.
	return s.ResolveConfirmedSignedAttemptFenced(ctx, claimID, observationID, token, b)
}

// nilChainClient328 also rejects typed nil pointers hidden inside a Go interface.
// Without this guard, an RPC client may panic instead of failing closed.
func nilChainClient328(client chain.ChainClient) bool {
	if client == nil {
		return true
	}
	v := reflect.ValueOf(client)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return v.IsNil()
	}
	return false
}
