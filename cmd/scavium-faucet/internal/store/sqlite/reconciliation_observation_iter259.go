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
	if s == nil || s.db == nil || ctx == nil || nilChainClient328(client) || !validReconciliationClaimIdentity3386(claimID) || minConfirmations == 0 || minConfirmations > math.MaxInt64 {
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
	// Iter2250: the observation INSERT must create exactly one durable row.
	// An AFTER INSERT trigger can manufacture a second observation with the
	// same authority, making a single RPC inspection appear to be two pieces
	// of evidence. The writer reservation makes this count stable until commit.
	var observationsBefore, maxExistingObservationID int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(MAX(id),0) FROM reconciliation_observations`).Scan(&observationsBefore, &maxExistingObservationID); err != nil {
		return nil, 0, fmt.Errorf("count observations before insert: %w", err)
	}
	// Iter2252: snapshot the complete historical row content, not just IDs.
	// A trigger can rewrite an old observation in place while preserving the
	// previous count and high-water mark. SQLite quote() encodes TEXT, BLOB,
	// INTEGER and NULL distinctly; typeof() protects physical storage class.
	historyBefore, err := snapshotObservationHistory2252(ctx, tx, maxExistingObservationID)
	if err != nil {
		return nil, 0, fmt.Errorf("snapshot historical observations: %w", err)
	}
	// Iter2254: a diagnostic observation must not silently rewrite the payout
	// destination, amount, token or request chronology. Snapshot the complete
	// request row under the writer reservation before the INSERT; the journal
	// postcondition below only checks status and updated_at.
	claimBefore, err := snapshotAllObservationClaims2256(ctx, tx)
	if err != nil {
		return nil, 0, fmt.Errorf("snapshot observation claim: %w", err)
	}
	// Iter2255: an INSERT trigger can rewrite another claim's signed journal
	// without touching the currently inspected claim. Preserve all existing
	// signed-attempt identities and exact stored values under the writer lock.
	journalBefore, err := snapshotObservationJournal2255(ctx, tx)
	if err != nil {
		return nil, 0, fmt.Errorf("snapshot signed journal: %w", err)
	}
	// Iter2264: a diagnostic INSERT trigger must not mint lease authority by
	// extending expires_at. ValidateReconciliationFenceTx intentionally permits
	// an already-renewed expiry, so validation alone cannot detect this mutation.
	// A legitimate renewal cannot interleave while this writer holds SQLite's
	// transaction reservation. Preserve the exact persisted fence row.
	fenceBefore, err := snapshotObservationFence2264(ctx, tx)
	if err != nil {
		return nil, 0, fmt.Errorf("snapshot observation fence: %w", err)
	}
	observedNow := time.Now().UTC().Format(time.RFC3339Nano)
	boolInt := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,?,?,?,?)`, claimID, hash, token.Generation, token.Owner, boolInt(report.Chain.ReceiptFound), boolInt(report.Chain.Confirmed), boolInt(report.Chain.Reverted), observedNow)
	if err != nil {
		return nil, 0, fmt.Errorf("persist diagnostic observation: %w", err)
	}
	observationID, err := result.LastInsertId()
	if err != nil || observationID <= 0 {
		return nil, 0, errors.New("missing inserted reconciliation observation identity")
	}
	// Iter2246: SQLite reports the outer INSERT as successful even when an
	// AFTER INSERT trigger deletes or rewrites the observation. Check the
	// exact persisted evidence inside the writer transaction before commit.
	// A missing or forged diagnostic row must not be returned as a durable
	// observation to the batch resolver or operator review workflow.
	var storedClaim, storedHash, storedOwner, observedAt string
	var storedGeneration, storedFound, storedConfirmed, storedReverted int64
	var observationClaimType, observationHashType, generationType, ownerType, foundType, confirmedType, revertedType, observedType string
	err = tx.QueryRowContext(ctx, `SELECT claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at,
		typeof(claim_id),typeof(tx_hash),typeof(fence_generation),typeof(fence_owner),typeof(receipt_found),typeof(confirmed),typeof(reverted),typeof(observed_at)
		FROM reconciliation_observations WHERE id=?`, observationID).Scan(&storedClaim, &storedHash, &storedGeneration, &storedOwner, &storedFound, &storedConfirmed, &storedReverted, &observedAt,
		&observationClaimType, &observationHashType, &generationType, &ownerType, &foundType, &confirmedType, &revertedType, &observedType)
	if err != nil || storedClaim != claimID || storedHash != hash || storedGeneration != token.Generation || storedOwner != token.Owner ||
		storedFound != int64(boolInt(report.Chain.ReceiptFound)) || storedConfirmed != int64(boolInt(report.Chain.Confirmed)) ||
		storedReverted != int64(boolInt(report.Chain.Reverted)) || observationClaimType != "text" || observationHashType != "text" ||
		generationType != "integer" || ownerType != "text" || foundType != "integer" || confirmedType != "integer" ||
		revertedType != "integer" || observedType != "text" {
		return nil, 0, errors.New("reconciliation observation write postcondition mismatch")
	}
	// Iter2249: a parseable timestamp is not proof of the instant actually
	// inserted. A trigger could substitute an arbitrary canonical instant and
	// pass the previous format-only postcondition. Bind evidence to the exact
	// timestamp generated by this invocation.
	if observedAt != observedNow {
		return nil, 0, errors.New("reconciliation observation timestamp changed during insert")
	}
	// Iter2251: a total-count delta alone does not protect previously durable
	// evidence. An AFTER INSERT trigger could delete an older observation and
	// create two new rows, yielding the expected +1 delta while destroying
	// historical evidence. Require all preexisting row identities to survive
	// and the newly inserted identity to be above the pre-insert high-water mark.
	// The write reservation keeps this snapshot stable until commit.
	var observationsAfter, survivingHistorical int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE id<=?) FROM reconciliation_observations`, maxExistingObservationID).Scan(&observationsAfter, &survivingHistorical); err != nil || observationsAfter != observationsBefore+1 || survivingHistorical != observationsBefore || observationID <= maxExistingObservationID {
		return nil, 0, errors.New("reconciliation observation insert replaced or duplicated durable evidence")
	}
	// Iter2252: compare every preexisting row with the same writer lock held.
	// An in-place mutation must roll back the entire INSERT transaction.
	historyAfter, err := snapshotObservationHistory2252(ctx, tx, maxExistingObservationID)
	if err != nil || !equalObservationHistory2252(historyBefore, historyAfter) {
		return nil, 0, errors.New("reconciliation observation insert altered historical evidence")
	}
	observedTime, err := parseStoredFenceExpiry916(observedAt)
	if err != nil || observedTime.IsZero() {
		return nil, 0, errors.New("reconciliation observation has noncanonical timestamp")
	}
	// Iter2248: an AFTER INSERT trigger can also rewrite the signed journal
	// or request state while leaving the observation row itself intact.
	// Recheck the exact signed bytes, identity, unresolved state and request
	// update timestamp after INSERT, under the same writer reservation.
	// Otherwise the observation would be committed against evidence that no
	// longer exists, even though the pre-insert snapshot was valid.
	var intact int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts a
		JOIN requests r ON r.id=a.claim_id
		WHERE a.claim_id=? AND r.status='sending' AND a.resolved_at IS NULL
		AND a.tx_hash=? AND a.sender_address=? AND a.nonce=? AND a.chain_id=?
		AND a.signed_tx=? AND a.prepared_at=? AND r.updated_at=?
		AND typeof(a.signed_tx)='blob' AND typeof(a.nonce)='integer'
		AND typeof(a.chain_id)='integer' AND typeof(a.prepared_at)='text'
		AND typeof(r.updated_at)='text'`, claimID, hash, sender, nonce, chainID, raw, prepared, updated).Scan(&intact)
	if err != nil || intact != 1 {
		return nil, 0, errors.New("signed journal changed during reconciliation observation insert")
	}
	claimAfter, err := snapshotAllObservationClaims2256(ctx, tx)
	if err != nil || !equalObservationClaims2256(claimBefore, claimAfter) {
		return nil, 0, errors.New("reconciliation observation insert altered payout claim")
	}
	journalAfter, err := snapshotObservationJournal2255(ctx, tx)
	if err != nil || !equalObservationJournal2255(journalBefore, journalAfter) {
		return nil, 0, errors.New("reconciliation observation insert altered signed journal history")
	}
	// Iter2264: reject trigger-side expiry extension or other fence rewrites
	// even when the resulting token would still pass ordinary live validation.
	fenceAfter, err := snapshotObservationFence2264(ctx, tx)
	if err != nil || fenceAfter != fenceBefore {
		return nil, 0, errors.New("reconciliation observation insert altered fence authority")
	}
	// Iter2247: the observation verification itself may consume the last
	// lease interval. Recheck authority inside the same write transaction;
	// never commit a diagnostic row under an expired or replaced fence.
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return nil, 0, fmt.Errorf("reconciliation fence lost before observation commit: %w", err)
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
	// Iter5214: the observation journal and final confirmation proof share a
	// signed SQLite integer domain for confirmation depth. Reject an overflow
	// at the common ingestion boundary, including immature and reverted
	// receipts: a later finality transition must not reinterpret a value
	// that could not be represented durably when it was first observed.
	if report.Chain.ReceiptFound && report.Chain.Confirmations > math.MaxInt64 {
		return errors.New("RPC observation confirmation depth exceeds signed integer range")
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

// Iter2260: use lossless hex encoding for every signed-journal field; SQLite
// quote(TEXT) silently truncates values at an embedded NUL byte.
// snapshotObservationJournal2255 captures all durable signed-attempt rows,
// including resolved history. This detects trigger-side rewrites or insertions
// outside the inspected claim; it never grants authority to rebroadcast.
func snapshotObservationJournal2255(ctx context.Context, tx *sql.Tx) (map[string][8]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT hex(CAST(claim_id AS BLOB))||':'||typeof(claim_id), hex(CAST(tx_hash AS BLOB))||':'||typeof(tx_hash),
		hex(CAST(signed_tx AS BLOB))||':'||typeof(signed_tx), hex(CAST(nonce AS BLOB))||':'||typeof(nonce),
		hex(CAST(sender_address AS BLOB))||':'||typeof(sender_address), hex(CAST(chain_id AS BLOB))||':'||typeof(chain_id),
		hex(CAST(prepared_at AS BLOB))||':'||typeof(prepared_at), hex(CAST(resolved_at AS BLOB))||':'||typeof(resolved_at)
		FROM signed_transaction_attempts ORDER BY claim_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string][8]string)
	for rows.Next() {
		var values [8]string
		if err := rows.Scan(&values[0], &values[1], &values[2], &values[3], &values[4], &values[5], &values[6], &values[7]); err != nil {
			return nil, err
		}
		// Iter2262: the map identity must use the same lossless, physically
		// typed representation as the snapshot. A raw claim_id decoded into
		// a Go string can collapse distinct SQLite TEXT and BLOB identities.
		// Such a collision must never mask a historical journal rewrite.
		if _, exists := result[values[0]]; exists {
			return nil, errors.New("duplicate typed signed journal identity")
		}
		result[values[0]] = values
	}
	return result, rows.Err()
}

func equalObservationJournal2255(before, after map[string][8]string) bool {
	if len(before) != len(after) {
		return false
	}
	for id, expected := range before {
		if actual, ok := after[id]; !ok || actual != expected {
			return false
		}
	}
	return true
}

// snapshotAllObservationClaims2256 preserves every request, not only the
// inspected claim. An observation INSERT trigger must not rewrite or delete
// unrelated pending/confirmed payouts while retaining the active journal.
// The caller owns the SQLite writer reservation for both snapshots.
// Iter2258: preserve each SQL column as a distinct typed value. The previous
// pipe-delimited concatenation was not an injective encoding: user-controlled
// TEXT may contain separators and SQL quote syntax. A trigger must never be
// able to exchange values across columns while preserving one concatenation.
// Iter2259: use hex(CAST(value AS BLOB)) instead of quote(value), because
// SQLite quote(TEXT) truncates at embedded NUL bytes. Include typeof() for
// every field and the request identity, so NULL and empty values differ.
func snapshotAllObservationClaims2256(ctx context.Context, tx *sql.Tx) (map[string][11]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT
        hex(CAST(id AS BLOB))||':'||typeof(id),
        hex(CAST(address AS BLOB))||':'||typeof(address),
        hex(CAST(amount_wei AS BLOB))||':'||typeof(amount_wei),
        hex(CAST(status AS BLOB))||':'||typeof(status),
        hex(CAST(reason AS BLOB))||':'||typeof(reason),
        hex(CAST(idempotency_key AS BLOB))||':'||typeof(idempotency_key),
        hex(CAST(created_at AS BLOB))||':'||typeof(created_at),
        hex(CAST(updated_at AS BLOB))||':'||typeof(updated_at),
        hex(CAST(retry_count AS BLOB))||':'||typeof(retry_count),
        hex(CAST(next_attempt_at AS BLOB))||':'||typeof(next_attempt_at),
        hex(CAST(token_id AS BLOB))||':'||typeof(token_id)
        FROM requests ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string][11]string)
	for rows.Next() {
		var values [11]string
		if err := rows.Scan(&values[0], &values[1], &values[2], &values[3], &values[4], &values[5], &values[6], &values[7], &values[8], &values[9], &values[10]); err != nil {
			return nil, err
		}
		if _, duplicate := result[values[0]]; duplicate {
			return nil, errors.New("duplicate typed payout request identity")
		}
		result[values[0]] = values
	}
	return result, rows.Err()
}

func equalObservationClaims2256(before, after map[string][11]string) bool {
	if len(before) != len(after) {
		return false
	}
	for id, expected := range before {
		if actual, ok := after[id]; !ok || actual != expected {
			return false
		}
	}
	return true
}

// Iter2263: retired the unused snapshotObservationClaim2254 helper. Its
// quote()-based, delimiter-concatenated fingerprint was lossy for embedded
// NUL bytes. The active caller uses snapshotAllObservationClaims2256, which
// compares lossless typed tuples for every request under the same write lock.

// Iter2261: use lossless hex encoding for historical observations too;
// quote(TEXT) cannot distinguish values that differ only after an embedded NUL.
// snapshotObservationHistory2252 reads immutable evidence under the caller's
// SQLite writer reservation. This is an integrity check, not an authorization
// to resolve or rebroadcast any signed transaction.
func snapshotObservationHistory2252(ctx context.Context, tx *sql.Tx, maxID int64) (map[int64][8]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id,
		hex(CAST(claim_id AS BLOB))||':'||typeof(claim_id), hex(CAST(tx_hash AS BLOB))||':'||typeof(tx_hash),
		hex(CAST(fence_generation AS BLOB))||':'||typeof(fence_generation), hex(CAST(fence_owner AS BLOB))||':'||typeof(fence_owner),
		hex(CAST(receipt_found AS BLOB))||':'||typeof(receipt_found), hex(CAST(confirmed AS BLOB))||':'||typeof(confirmed),
		hex(CAST(reverted AS BLOB))||':'||typeof(reverted), hex(CAST(observed_at AS BLOB))||':'||typeof(observed_at)
		FROM reconciliation_observations WHERE id<=? ORDER BY id`, maxID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	history := make(map[int64][8]string)
	for rows.Next() {
		var id int64
		var values [8]string
		if err := rows.Scan(&id, &values[0], &values[1], &values[2], &values[3], &values[4], &values[5], &values[6], &values[7]); err != nil {
			return nil, err
		}
		if _, exists := history[id]; exists {
			return nil, errors.New("duplicate historical observation identity")
		}
		history[id] = values
	}
	return history, rows.Err()
}

func equalObservationHistory2252(before, after map[int64][8]string) bool {
	if len(before) != len(after) {
		return false
	}
	for id, expected := range before {
		if actual, ok := after[id]; !ok || actual != expected {
			return false
		}
	}
	return true
}

// snapshotObservationFence2264 captures the entire authority row losslessly.
// The single-row invariant is enforced by id=1; missing or duplicated authority
// fails closed. The caller holds a SQLite write reservation across both reads.
func snapshotObservationFence2264(ctx context.Context, tx *sql.Tx) ([3]string, error) {
	var values [3]string
	err := tx.QueryRowContext(ctx, `SELECT
		hex(CAST(generation AS BLOB))||':'||typeof(generation),
		hex(CAST(owner AS BLOB))||':'||typeof(owner),
		hex(CAST(expires_at AS BLOB))||':'||typeof(expires_at)
		FROM reconciliation_fence WHERE id=1`).Scan(&values[0], &values[1], &values[2])
	return values, err
}
