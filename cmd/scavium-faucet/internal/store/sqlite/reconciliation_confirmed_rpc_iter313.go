package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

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
	if nilChainClient328(client) || claimID == "" || strings.TrimSpace(claimID) != claimID || minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return errors.New("invalid fenced RPC recovery input")
	}
	// Iter1316: an operator-confirmed payout requires canonical header RPC.
	// A receipt-only provider cannot establish that a mined receipt belongs
	// to the canonical chain, even if it reports enough confirmations.
	if canonical, ok := client.(chain.CanonicalHeaderClient); !ok || nilReconciliationClient806(canonical) {
		return errors.New("fenced confirmation requires canonical header RPC")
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
	return s.resolveRecordedConfirmedInspectionWithToken2173(ctx, client, claimID, minConfirmations, func() ReconciliationFence { return token }, observed, observationID)
}

// Iter2173: the second canonical RPC may outlive multiple lease renewals.
// Read the synchronized token provider before the preflight AND after RPC;
// a stale copied token must never prevent a valid renewed owner from resolving
// its durable observation. The final SQLite commit still independently fences.
func (s *Store) resolveRecordedConfirmedInspectionWithToken2173(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64, liveToken func() ReconciliationFence, observed *SendingRPCInspection, observationID int64) error {
	if liveToken == nil {
		return errors.New("recorded confirmation requires live token provider")
	}
	// Iter2175: never invoke an external token callback for an invalid store or
	// canceled context. A callback may touch worker state; fail closed before
	// calling it, and avoid a nil-store panic or unwanted side effects.
	// Reject invalid internal invocations before dereferencing the context or
	// issuing a second RPC read. A canceled recovery cannot authorize commit.
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("recorded signed payout resolution requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if nilChainClient328(client) || observed == nil || observationID <= 0 || claimID == "" || strings.TrimSpace(claimID) != claimID || observed.ClaimID != claimID || minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return errors.New("invalid recorded signed payout observation")
	}
	// Iter1317: batch and internal callers must not bypass the canonical
	// header requirement by supplying an already-recorded observation.
	if canonical, ok := client.(chain.CanonicalHeaderClient); !ok || nilReconciliationClient806(canonical) {
		return errors.New("recorded confirmation requires canonical header RPC")
	}
	// Iter1314: the resolver is an internal boundary used by single and batch
	// recovery. Refuse detached or malformed evidence before another RPC read.
	if err := validateRecordedInspection1310(observed); err != nil || observed.Evidence.ClaimID != claimID ||
		observed.Evidence.UnresolvedAttempt == nil ||
		observed.Chain.Hash.Hex() != observed.Evidence.UnresolvedAttempt.TxHash {
		return errors.New("recorded confirmation is detached from signed journal evidence")
	}
	// Iter1320: a caller-supplied observation without a committed receipt
	// fingerprint cannot authorize a second RPC pass, even if the receipt
	// status flags claim success. The fingerprint is checked again after RPC.
	if observed.Chain.ReceiptEvidenceHash == (common.Hash{}) {
		return errors.New("recorded confirmation lacks canonical receipt fingerprint")
	}
	// Iter1321: reject incomplete or contradictory historical receipt
	// metadata before performing remote work. Never normalize bad evidence
	// by silently replacing it with the result of a second inspection.
	if observed.Chain.BlockHash == (common.Hash{}) || observed.Chain.BlockNumber == 0 ||
		observed.Chain.BlockNumber > math.MaxInt64 || observed.Chain.GasUsed < 21000 ||
		observed.Chain.GasUsed > math.MaxInt64 || observed.Chain.ReceiptStatus != 1 {
		return errors.New("recorded confirmation has invalid canonical receipt metadata")
	}
	if !observed.Chain.ReceiptFound || !observed.Chain.Confirmed || observed.Chain.Reverted ||
		observed.Chain.Confirmations < minConfirmations || observed.Chain.Confirmations > math.MaxInt64 {
		return errors.New("signed payout has no final successful receipt")
	}
	// Iter2176: reject detached evidence before consulting worker authority.
	token := liveToken()
	// Iter1318: a stale or malformed reconciliation worker must not issue
	// the second canonical RPC inspection. A fresh fence is required at the
	// start of this phase, not only at the eventual SQLite commit.
	if token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return errors.New("invalid recorded confirmation reconciliation fence")
	}
	if err := s.validateReconciliationFenceRead321(ctx, token); err != nil {
		return fmt.Errorf("recorded confirmation fence preflight: %w", err)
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
	// Iter1315: the second inspection must still describe the exact signed
	// attempt and request observed before RPC, not merely the same receipt.
	if err := validateRecordedInspection1310(fresh); err != nil || fresh.ClaimID != claimID ||
		fresh.Evidence.ClaimID != claimID || fresh.Evidence.UnresolvedAttempt == nil ||
		*fresh.Evidence.UnresolvedAttempt != *observed.Evidence.UnresolvedAttempt ||
		!fresh.Evidence.UpdatedAt.Equal(observed.Evidence.UpdatedAt) {
		return errors.New("signed journal evidence changed between RPC inspections")
	}
	a, b := observed.Chain, fresh.Chain
	// Iter5211: the second RPC result must satisfy the same durable numeric
	// bounds as the first observation. A provider can change confirmation depth
	// without changing receipt identity; never pass an overflowing depth to the
	// SQLite confirmation proof or let the result depend on RPC call order.
	if !b.ReceiptFound || !b.Confirmed || b.Reverted || b.Confirmations < minConfirmations ||
		b.Confirmations > math.MaxInt64 ||
		a.Hash != b.Hash || a.BlockHash != b.BlockHash || a.BlockNumber != b.BlockNumber || a.GasUsed != b.GasUsed ||
		a.ReceiptStatus != b.ReceiptStatus || a.ReceiptEvidenceHash == (common.Hash{}) ||
		b.ReceiptEvidenceHash == (common.Hash{}) || a.ReceiptEvidenceHash != b.ReceiptEvidenceHash {
		return errors.New("canonical receipt changed between RPC inspections")
	}
	// Resolve only the observation created by THIS invocation. A concurrent
	// observation must supersede it rather than being silently adopted.
	// Iter2173: never reuse the token captured before the second RPC. A
	// heartbeat may have extended its expiry while that RPC was in flight.
	token = liveToken()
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
