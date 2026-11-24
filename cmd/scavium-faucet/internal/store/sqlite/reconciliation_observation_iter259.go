package sqlite

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// InspectAndRecordSendingObservation records a diagnostic RPC observation only
// while holding the exact live database fence. It NEVER changes a payout status,
// resolves a signed attempt, frees a nonce, or authorizes broadcasting.
// RPC is called outside a write transaction. The write transaction revalidates
// the fence and the exact signed journal bytes before recording the observation.
func (s *Store) InspectAndRecordSendingObservation(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64, token ReconciliationFence) (*SendingRPCInspection, error) {
	report, _, err := s.inspectAndRecordSendingObservationWithID(ctx, client, claimID, minConfirmations, token)
	return report, err
}

func (s *Store) inspectAndRecordSendingObservationWithID(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64, token ReconciliationFence) (*SendingRPCInspection, int64, error) {
	return s.inspectAndRecordSendingObservationWithToken2169(ctx, client, claimID, minConfirmations, func() ReconciliationFence { return token })
}

func (s *Store) inspectAndRecordSendingObservationWithToken2169(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64, liveToken func() ReconciliationFence) (*SendingRPCInspection, int64, error) {
	// Iter2171: a missing token provider must fail closed before invocation.
	// The renewing operator normally supplies a synchronized callback, but
	// internal callers and future adapters must not panic on nil input.
	if liveToken == nil {
		return nil, 0, errors.New("fenced observation requires live token provider")
	}
	// Reject invalid operator input before opening SQLite or issuing RPC.
	if s == nil || s.db == nil || ctx == nil || nilChainClient328(client) || claimID == "" || minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return nil, 0, errors.New("invalid fenced observation input")
	}
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	token := liveToken()
	if token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return nil, 0, errors.New("invalid reconciliation fence")
	}
	// Preflight ensures an expired or stale worker never initiates RPC.
	pre, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	if err = ValidateReconciliationFenceTx(ctx, pre, token); err != nil {
		_ = pre.Rollback()
		return nil, 0, fmt.Errorf("reconciliation fence preflight: %w", err)
	}
	if err = pre.Rollback(); err != nil {
		return nil, 0, err
	}
	before, err := s.LoadUnresolvedSendingPayout(ctx, claimID)
	if err != nil {
		return nil, 0, err
	}
	report, err := s.InspectUnresolvedSendingOnChain(ctx, client, claimID, minConfirmations)
	if err != nil {
		return nil, 0, err
	}
	if err := validateRecordedInspection1310(report); err != nil {
		return nil, 0, err
	}
	// Iter1308: never persist an observation detached from its claim or
	// signed journal snapshot, even if a future RPC adapter returns an
	// incomplete diagnostic report without an error.
	if report == nil || report.ClaimID != claimID || report.Evidence.ClaimID != claimID || report.Evidence.UnresolvedAttempt == nil ||
		report.Evidence.UnresolvedAttempt.TxHash != before.Identity.TxHash ||
		report.Evidence.UnresolvedAttempt.SenderAddress != before.Identity.SenderAddress ||
		report.Evidence.UnresolvedAttempt.Nonce != before.Identity.Nonce ||
		report.Evidence.UnresolvedAttempt.ChainID != before.Identity.ChainID ||
		!report.Evidence.UnresolvedAttempt.PreparedAt.Equal(before.PreparedAt) ||
		report.Chain.Hash.Hex() != before.Identity.TxHash {
		return nil, 0, errors.New("RPC observation does not match signed claim identity")
	}
	// Iter2169: RPC may span multiple successful lease renewals. Bind the
	// subsequent write transaction to the latest published token.
	token = liveToken()
	snapshot, err := s.LoadUnresolvedSendingPayout(ctx, claimID)
	if err != nil {
		return nil, 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	// Take the SQLite write reservation before reading evidence. Never compare
	// RFC3339Nano timestamps as strings: optional fractional seconds break
	// lexicographical ordering. ValidateReconciliationFenceTx parses the time.
	// Otherwise a
	// deferred read transaction may race another writer before the INSERT.
	lock, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation WHERE id=1 AND generation=? AND owner=?`, token.Generation, token.Owner)
	if err != nil {
		return nil, 0, fmt.Errorf("reserve reconciliation writer: %w", err)
	}
	locked, err := lock.RowsAffected()
	if err != nil || locked != 1 {
		return nil, 0, errors.New("reconciliation writer lost its fence")
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return nil, 0, fmt.Errorf("reconciliation fence expired during RPC: %w", err)
	}
	if before.Identity != snapshot.Identity || before.ClaimID != snapshot.ClaimID || !before.PreparedAt.Equal(snapshot.PreparedAt) || !bytes.Equal(before.SignedTx, snapshot.SignedTx) {
		return nil, 0, errors.New("signed journal changed during RPC observation")
	}
	// Recheck journal and request state under the SAME write transaction as the
	// observation INSERT, preventing a state mutation between validation and write.
	var status, hash, sender, prepared, updated string
	var nonce, chainID int64
	var raw []byte
	var resolvedType, claimType, statusType, hashType, senderType, nonceType, chainType, rawType, preparedType, updatedType string
	err = tx.QueryRowContext(ctx, `SELECT r.status,a.tx_hash,a.sender_address,a.nonce,a.chain_id,a.signed_tx,typeof(a.resolved_at),a.prepared_at,r.updated_at,
		typeof(r.id),typeof(r.status),typeof(a.tx_hash),typeof(a.sender_address),typeof(a.nonce),typeof(a.chain_id),typeof(a.signed_tx),typeof(a.prepared_at),typeof(r.updated_at)
		FROM requests r JOIN signed_transaction_attempts a ON a.claim_id=r.id WHERE r.id=?`, claimID).Scan(&status, &hash, &sender, &nonce, &chainID, &raw, &resolvedType, &prepared, &updated,
		&claimType, &statusType, &hashType, &senderType, &nonceType, &chainType, &rawType, &preparedType, &updatedType)
	if err != nil {
		return nil, 0, fmt.Errorf("recheck journal inside fence: %w", err)
	}
	// SQLite drivers may coerce BLOB values into Go strings. Verify the physical
	// storage class before trusting evidence for a durable RPC observation.
	if claimType != "text" || statusType != "text" || hashType != "text" || senderType != "text" || nonceType != "integer" || chainType != "integer" || rawType != "blob" || preparedType != "text" || updatedType != "text" {
		return nil, 0, errors.New("corrupt sending journal SQLite storage types during fenced observation")
	}
	if status != "sending" || resolvedType != "null" || hash != snapshot.Identity.TxHash || sender != snapshot.Identity.SenderAddress || nonce != snapshot.Identity.Nonce || chainID != snapshot.Identity.ChainID || !bytes.Equal(raw, snapshot.SignedTx) {
		return nil, 0, errors.New("journal changed before fenced observation")
	}
	preparedAt, err := time.Parse(time.RFC3339Nano, prepared)
	if err != nil || !preparedAt.Equal(snapshot.PreparedAt) {
		return nil, 0, errors.New("prepared timestamp changed before fenced observation")
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updated)
	if err != nil || !updatedAt.Equal(report.Evidence.UpdatedAt) {
		return nil, 0, errors.New("claim updated during fenced observation")
	}
	// Ensure a second signed attempt or sending claim has not appeared.
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&count); err != nil || count != 1 {
		return nil, 0, errors.New("ambiguous signed attempt during fenced observation")
	}
	// A batch may contain several independent sending requests. Only the
	// identity being inspected must remain unique and in sending state.
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id=? AND status='sending'`, claimID).Scan(&count); err != nil || count != 1 {
		return nil, 0, errors.New("ambiguous sending claim during fenced observation")
	}
	// Validate again immediately before persistence, including a lease that
	// might have expired while reading the journal inside this transaction.
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return nil, 0, fmt.Errorf("reconciliation fence expired before insert: %w", err)
	}
	boolInt := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,?,?,?,?)`, claimID, hash, token.Generation, token.Owner, boolInt(report.Chain.ReceiptFound), boolInt(report.Chain.Confirmed), boolInt(report.Chain.Reverted), time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return nil, 0, fmt.Errorf("persist diagnostic observation: %w", err)
	}
	observationID, err := result.LastInsertId()
	if err != nil || observationID <= 0 {
		return nil, 0, errors.New("missing inserted reconciliation observation identity")
	}
	// Iter997: cancellation after observation INSERT must roll back the
	// diagnostic row rather than intentionally committing stale evidence.
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	return report, observationID, nil
}

// validateRecordedInspection1310 rejects contradictory diagnostics before a
// durable observation is written; reverted receipts may still be confirmed.
func validateRecordedInspection1310(report *SendingRPCInspection) error {
	if report == nil || report.Evidence.Classification != SendingUnresolvedJournal ||
		report.Evidence.SignedAttemptCount != 1 || report.Evidence.UnresolvedSignedAttemptCount != 1 ||
		report.Evidence.UpdatedAt.IsZero() {
		return errors.New("RPC observation has invalid sending inventory evidence")
	}
	// Iter1341: mutually exclusive terminal states cannot authorize recovery.
	if report.Chain.Confirmed && report.Chain.Reverted {
		return errors.New("RPC observation cannot be both confirmed and reverted")
	}
	if (report.Chain.Confirmed && !report.Chain.ReceiptFound) ||
		(report.Chain.Reverted && !report.Chain.ReceiptFound) ||
		(!report.Chain.ReceiptFound && report.Chain.Confirmations != 0) ||
		(report.Chain.Confirmed && report.Chain.Confirmations == 0) {
		return errors.New("RPC observation has contradictory receipt status")
	}
	// Iter1347: a receipt with a failed EVM execution cannot be marked
	// confirmed as a successful payout, regardless of confirmation depth.
	if report.Chain.Confirmed && report.Chain.ReceiptStatus != 1 {
		return errors.New("RPC observation confirms a failed EVM execution")
	}
	// Iter1351: a confirmed payment must carry a cryptographic receipt
	// fingerprint at the shared diagnostic boundary, not only at the final
	// resolver. This prevents a caller from treating partial RPC evidence as
	// a successful confirmation.
	if report.Chain.Confirmed && report.Chain.ReceiptEvidenceHash == (common.Hash{}) {
		return errors.New("confirmed RPC observation lacks receipt evidence fingerprint")
	}
	// Iter1352: a successful confirmed transfer must include its actual
	// receipt gas consumption. Zero is not a mined EVM execution and must
	// not be silently accepted as a valid final payment.
	if report.Chain.Confirmed && report.Chain.GasUsed == 0 {
		return errors.New("confirmed RPC observation lacks receipt gas consumption")
	}
	// Iter1344: a receipt status is an EVM execution outcome, not an
	// arbitrary provider integer. Reject malformed RPC data before it is
	// persisted as operator evidence, even when finality is insufficient.
	if report.Chain.ReceiptFound && report.Chain.ReceiptStatus > 1 {
		return errors.New("RPC observation has invalid EVM receipt execution status")
	}
	// Iter1345: receipt gas consumption must fit the SQLite integer domain.
	// Otherwise a later persistence or confirmation path could interpret
	// the same receipt differently due to integer conversion.
	if report.Chain.ReceiptFound && report.Chain.GasUsed > math.MaxInt64 {
		return errors.New("RPC observation receipt gas exceeds signed integer range")
	}
	// Iter1346: block height shares the same signed SQLite boundary as
	// confirmation and recovery. Reject an overflow at evidence ingestion.
	if report.Chain.ReceiptFound && report.Chain.BlockNumber > math.MaxInt64 {
		return errors.New("RPC observation block number exceeds signed integer range")
	}
	// Iter1325: an unmined attempt has no receipt metadata. A provider
	// reporting a phantom block or receipt fingerprint must fail closed.
	if !report.Chain.ReceiptFound && (report.Chain.BlockHash != (common.Hash{}) ||
		report.Chain.BlockNumber != 0 || report.Chain.GasUsed != 0 ||
		report.Chain.ReceiptStatus != 0 || report.Chain.ReceiptEvidenceHash != (common.Hash{})) {
		return errors.New("RPC observation without receipt has mined metadata")
	}
	// Iter1326: even an immature or reverted receipt must be associated with
	// a concrete mined block. Do not persist a partial receipt as evidence.
	if report.Chain.ReceiptFound && (report.Chain.BlockHash == (common.Hash{}) ||
		report.Chain.BlockNumber == 0) {
		return errors.New("RPC observation receipt lacks block identity")
	}
	return nil
}
