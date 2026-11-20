package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// SendingRecoveryEvidence is read-only evidence for operator triage. None of
// these categories authorizes release, retry or broadcast of a payout.
type SendingRecoveryEvidence struct {
	ClaimID                      string
	UpdatedAt                    time.Time
	SignedAttemptCount           int
	UnresolvedSignedAttemptCount int
	Classification               string
	// UnresolvedAttempt contains the on-chain lookup coordinates for an
	// unresolved signed transaction. It deliberately excludes signed_tx bytes
	// and does not authorize a broadcast, retry, or reservation release.
	UnresolvedAttempt *UnresolvedPayoutReference
}

// UnresolvedPayoutReference identifies evidence that an operator can reconcile
// against RPC. A missing receipt is NOT proof that a payout was never sent.
type UnresolvedPayoutReference struct {
	TxHash        string
	SenderAddress string
	Nonce         int64
	ChainID       int64
	PreparedAt    time.Time
}

const (
	SendingNoJournal         = "unknown_broadcast_no_journal"
	SendingUnresolvedJournal = "signed_attempt_unresolved"
	SendingResolvedJournal   = "signed_history_resolved_but_sending"
)

// InspectSendingRecoveryEvidence uses one SQLite read transaction so request
// state and journal counts describe the same snapshot. It intentionally does
// not read signed transaction bytes or modify any state.
func (s *Store) InspectSendingRecoveryEvidence(ctx context.Context) ([]SendingRecoveryEvidence, error) {
	return s.inspectSendingRecoveryEvidenceWithCount886(ctx, nil)
}

// inspectSendingRecoveryEvidenceWithCount886 returns both inventories from the
// same SQLite snapshot. The optional count is only published after commit.
func (s *Store) inspectSendingRecoveryEvidenceWithCount886(ctx context.Context, unresolvedCount *int) ([]SendingRecoveryEvidence, error) {
	// Iter448: operator-facing inspection must fail closed for a nil store/DB.
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("sending recovery inspection requires sqlite store")
	}
	if ctx == nil {
		return nil, fmt.Errorf("sending recovery inspection requires context")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin sending inspection: %w", err)
	}
	defer tx.Rollback()
	// Iter887: the operator preflight must enforce the same historical
	// identity/nonce invariants as payout preparation and journal readers.
	// Resolved rows are durable payout evidence, not disposable history.
	// Keep both checks inside the inventory snapshot; a malformed historical
	// sender or nonce must never be silently omitted from the classification.
	if err := rejectMalformedSignedHistoricalIdentity883(ctx, tx); err != nil {
		return nil, fmt.Errorf("sending recovery historical identity: %w", err)
	}
	if err := rejectDuplicateSignedNonce884(ctx, tx); err != nil {
		return nil, fmt.Errorf("sending recovery historical nonce: %w", err)
	}
	// Iter895: preflight must enforce the same timestamp integrity contract as
	// signed-attempt readers. A resolved row with invalid chronology, or an
	// unresolved row with malformed preparation time, must not disappear from
	// the operator inventory merely because its parent is no longer sending.
	// Both checks share this inspection's SQLite snapshot.
	if err := rejectMalformedSignedResolution878(ctx, tx); err != nil {
		return nil, fmt.Errorf("sending recovery signed resolution: %w", err)
	}
	if err := rejectMalformedUnresolvedPreparation880(ctx, tx); err != nil {
		return nil, fmt.Errorf("sending recovery signed preparation: %w", err)
	}
	// Iter1068: include ASCII control whitespace (tabs/newlines/CR) in the
	// ambiguous-status guard; SQLite default TRIM removes only ordinary spaces.
	// Iter1060: malformed SQLite storage classes or padded status strings can
	// conceal an active payout reservation from WHERE status='sending'. Reject
	// such ambiguous rows before reporting an empty/safe inventory. This is
	// read-only and shares the journal snapshot.
	var ambiguousID string
	err = tx.QueryRowContext(ctx, `SELECT CAST(id AS TEXT) FROM requests
	 WHERE LOWER(TRIM(CAST(status AS TEXT), char(9)||char(10)||char(11)||char(12)||char(13)||' ')) = 'sending'
	 AND (typeof(status) <> 'text' OR status <> 'sending')
	 ORDER BY CAST(id AS TEXT) LIMIT 1`).Scan(&ambiguousID)
	if err == nil {
		return nil, fmt.Errorf("ambiguous sending reservation status for claim %q", ambiguousID)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect ambiguous sending reservation status: %w", err)
	}
	// The payout reservation contract permits at most one sending claim per
	// database. Multiple rows indicate a legacy or out-of-band violation;
	// return an error rather than an apparently actionable inventory.
	var sendingCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status = 'sending'`).Scan(&sendingCount); err != nil {
		return nil, fmt.Errorf("count active sending reservations: %w", err)
	}
	if sendingCount > 1 {
		return nil, fmt.Errorf("exclusive payout invariant violated: %d sending reservations", sendingCount)
	}
	// An unresolved signed nonce cannot safely belong to two different
	// claims for the same chain and sender. This is diagnostic only: do not
	// infer that either transaction was or was not broadcast.
	var collisionChain int64
	var collisionSender string
	var collisionNonce int64
	err = tx.QueryRowContext(ctx, `SELECT chain_id, LOWER(TRIM(sender_address)), nonce
	 FROM signed_transaction_attempts WHERE resolved_at IS NULL
	 GROUP BY chain_id, LOWER(TRIM(sender_address)), nonce
	 HAVING COUNT(DISTINCT claim_id) > 1
	 ORDER BY chain_id, LOWER(TRIM(sender_address)), nonce LIMIT 1`).Scan(&collisionChain, &collisionSender, &collisionNonce)
	if err == nil {
		return nil, fmt.Errorf("unresolved signed nonce collision (chain=%d sender=%q nonce=%d)", collisionChain, collisionSender, collisionNonce)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect unresolved signed nonce collisions: %w", err)
	}
	// A transaction hash must identify a single journal entry, including when
	// case differs or both entries belong to the same claim. Duplicate rows
	// can conceal inconsistent resolution evidence.
	var duplicateHash string
	err = tx.QueryRowContext(ctx, `SELECT LOWER(TRIM(tx_hash)) FROM signed_transaction_attempts
	 GROUP BY LOWER(TRIM(tx_hash)) HAVING COUNT(*) > 1
	 ORDER BY LOWER(TRIM(tx_hash)) LIMIT 1`).Scan(&duplicateHash)
	if err == nil {
		return nil, fmt.Errorf("duplicate signed transaction hash: %q", duplicateHash)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect duplicate signed transaction hashes: %w", err)
	}
	// Validate the physical SQLite storage classes before relational checks.
	// A BLOB claim_id does not match its TEXT parent under SQLite equality,
	// and would otherwise be misdiagnosed as an orphan instead of corruption.
	var nonTextClaim string
	err = tx.QueryRowContext(ctx, `SELECT CAST(claim_id AS TEXT) FROM signed_transaction_attempts
	 WHERE typeof(claim_id) <> 'text' OR typeof(tx_hash) <> 'text'
	 OR typeof(sender_address) <> 'text'
	 ORDER BY rowid LIMIT 1`).Scan(&nonTextClaim)
	if err == nil {
		return nil, fmt.Errorf("non-text signed journal identity for claim %q", nonTextClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect signed journal identity storage classes: %w", err)
	}
	// A journal detached from an active sending reservation is a separate
	// recovery hazard. Do not present a clean sending inventory while such
	// evidence exists elsewhere in the same database.
	var detachedClaim string
	err = tx.QueryRowContext(ctx, `SELECT a.claim_id FROM signed_transaction_attempts a
	 LEFT JOIN requests r ON r.id = a.claim_id
	 WHERE a.resolved_at IS NULL AND (r.id IS NULL OR r.status IS NULL OR r.status <> 'sending')
	 ORDER BY a.claim_id LIMIT 1`).Scan(&detachedClaim)
	if err == nil {
		return nil, fmt.Errorf("unresolved signed journal outside sending reservation for claim %q", detachedClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect detached signed journal: %w", err)
	}
	// Even a resolved signed journal must retain its parent claim. An orphan
	// cannot be audited against the original payout and must not be silently
	// treated as harmless historical evidence.
	var orphanClaim string
	err = tx.QueryRowContext(ctx, `SELECT a.claim_id FROM signed_transaction_attempts a
	 LEFT JOIN requests r ON r.id = a.claim_id
	 WHERE r.id IS NULL ORDER BY a.claim_id LIMIT 1`).Scan(&orphanClaim)
	if err == nil {
		return nil, fmt.Errorf("signed journal references missing claim %q", orphanClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect signed journal claim references: %w", err)
	}
	// Iter442: a claim that can return to the payout queue must not retain
	// ANY signed history, including resolved attempts. Received and validated
	// claims can be promoted to queued by recovery/validation; paused claims
	// can be resumed. A historical resolution is never permission to repay.
	var replayClaim string
	err = tx.QueryRowContext(ctx, `SELECT a.claim_id FROM signed_transaction_attempts a
	 JOIN requests r ON r.id = a.claim_id
	 WHERE r.status IN ('received','validated','queued','paused') ORDER BY a.claim_id LIMIT 1`).Scan(&replayClaim)
	if err == nil {
		return nil, fmt.Errorf("nonterminal claim has signed payout history (possible replay) for claim %q", replayClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect nonterminal payout replay risk: %w", err)
	}
	// Iter215: a resolved journal is only meaningful when its parent claim
	// retains a canonical TEXT identity and a recognized TEXT lifecycle state.
	// An out-of-band mutation must not make a historical payout look harmless.
	var invalidParent string
	err = tx.QueryRowContext(ctx, `SELECT a.claim_id FROM signed_transaction_attempts a
	 JOIN requests r ON r.id = a.claim_id
	 WHERE typeof(r.id) <> 'text' OR typeof(r.status) <> 'text'
	 OR r.id <> TRIM(r.id) OR TRIM(r.id) = ''
	 OR r.status NOT IN ('received','validated','queued','sending','sent','confirmed','failed','rejected','paused')
	 ORDER BY a.claim_id LIMIT 1`).Scan(&invalidParent)
	if err == nil {
		return nil, fmt.Errorf("invalid signed journal parent identity or status for claim %q", invalidParent)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect signed journal parent lifecycle: %w", err)
	}
	// Iter219: validate the complete chronology of every journal parent,
	// including historical resolved claims outside the active sending set.
	// Otherwise a corrupted historical request can appear harmless during
	// startup, while the runtime reservation preflight rejects it later.
	parentRows, err := tx.QueryContext(ctx, `SELECT DISTINCT r.id, r.created_at, r.updated_at,
	 typeof(r.created_at), typeof(r.updated_at)
	 FROM signed_transaction_attempts a JOIN requests r ON r.id = a.claim_id`)
	if err != nil {
		return nil, fmt.Errorf("read signed journal parent chronology: %w", err)
	}
	for parentRows.Next() {
		var parentID, created, updated, createdType, updatedType string
		if err := parentRows.Scan(&parentID, &created, &updated, &createdType, &updatedType); err != nil {
			parentRows.Close()
			return nil, fmt.Errorf("scan signed journal parent chronology: %w", err)
		}
		if createdType != "text" || updatedType != "text" {
			parentRows.Close()
			return nil, fmt.Errorf("non-text signed journal parent timestamps for claim %q", parentID)
		}
		createdAt, parseErr := time.Parse(time.RFC3339Nano, created)
		if parseErr != nil {
			parentRows.Close()
			return nil, fmt.Errorf("invalid signed journal parent creation for claim %q: %w", parentID, parseErr)
		}
		updatedAt, parseErr := time.Parse(time.RFC3339Nano, updated)
		if parseErr != nil {
			parentRows.Close()
			return nil, fmt.Errorf("invalid signed journal parent update for claim %q: %w", parentID, parseErr)
		}
		if updatedAt.Before(createdAt) {
			parentRows.Close()
			return nil, fmt.Errorf("signed journal parent update precedes creation for claim %q", parentID)
		}
	}
	if err := parentRows.Err(); err != nil {
		parentRows.Close()
		return nil, fmt.Errorf("iterate signed journal parent chronology: %w", err)
	}
	if err := parentRows.Close(); err != nil {
		return nil, fmt.Errorf("close signed journal parent chronology: %w", err)
	}
	// Iter1062: resolved journal rows are durable evidence even when their
	// parent is no longer sending. Reject corrupt historical payout amounts
	// and retry counters in the same snapshot before declaring startup safe.
	historicalRows, err := tx.QueryContext(ctx, `SELECT DISTINCT r.id, r.address, r.amount_wei,
		r.retry_count, typeof(r.address), typeof(r.amount_wei), typeof(r.retry_count)
		FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id`)
	if err != nil {
		return nil, fmt.Errorf("read signed journal parent amounts: %w", err)
	}
	for historicalRows.Next() {
		var id, recipient, amount, recipientType, amountType, retryType string
		var retry int64
		if err := historicalRows.Scan(&id, &recipient, &amount, &retry, &recipientType, &amountType, &retryType); err != nil {
			historicalRows.Close()
			return nil, fmt.Errorf("scan signed journal parent amounts: %w", err)
		}
		// Iter1064: a resolved signed journal is permanent payout evidence.
		// Its recipient must remain a valid TEXT EVM address even when the
		// parent is confirmed and no active sending reservation exists.
		if recipientType != "text" || !common.IsHexAddress(recipient) || strings.TrimSpace(recipient) != recipient {
			historicalRows.Close()
			return nil, fmt.Errorf("invalid signed journal parent recipient for claim %q", id)
		}
		parsed, valid := new(big.Int).SetString(amount, 10)
		if amountType != "text" || !valid || parsed.Sign() <= 0 || retryType != "integer" || retry < 0 {
			historicalRows.Close()
			return nil, fmt.Errorf("invalid signed journal parent amount or retry count for claim %q", id)
		}
	}
	if err := historicalRows.Err(); err != nil {
		historicalRows.Close()
		return nil, fmt.Errorf("iterate signed journal parent amounts: %w", err)
	}
	if err := historicalRows.Close(); err != nil {
		return nil, fmt.Errorf("close signed journal parent amounts: %w", err)
	}
	// An empty resolved_at is not a valid resolution marker, and more than
	// one unresolved signed attempt for one claim violates the journal
	// invariant. Neither condition may be reported as a recoverable case.
	var corruptClaim string
	err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts
	 WHERE claim_id IS NULL OR TRIM(claim_id) = ''
	 OR resolved_at = '' OR tx_hash IS NULL OR TRIM(tx_hash) = ''
	 OR signed_tx IS NULL OR length(signed_tx) = 0
	 OR typeof(signed_tx) <> 'blob'
	 OR sender_address IS NULL OR TRIM(sender_address) = ''
	 OR prepared_at IS NULL OR TRIM(prepared_at) = ''
	 OR nonce IS NULL OR nonce < 0 OR chain_id IS NULL OR chain_id <= 0
  OR claim_id <> TRIM(claim_id)
	 GROUP BY claim_id ORDER BY claim_id LIMIT 1`).Scan(&corruptClaim)
	if err == nil {
		return nil, fmt.Errorf("invalid signed journal metadata for claim %q", corruptClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect signed journal metadata: %w", err)
	}
	// SQL non-empty checks cannot establish that operator timestamps are
	// parseable. Validate the journal's complete timestamp set in the same
	// read snapshot before returning any recovery classification.
	journalRows, err := tx.QueryContext(ctx, `SELECT claim_id, prepared_at, resolved_at, typeof(prepared_at), typeof(resolved_at), typeof(claim_id), typeof(tx_hash), typeof(sender_address) FROM signed_transaction_attempts`)
	if err != nil {
		return nil, fmt.Errorf("read journal timestamps: %w", err)
	}
	for journalRows.Next() {
		var claimID, prepared string
		var resolved sql.NullString
		var preparedType, resolvedType, claimType, hashType, senderType string
		if err := journalRows.Scan(&claimID, &prepared, &resolved, &preparedType, &resolvedType, &claimType, &hashType, &senderType); err != nil {
			journalRows.Close()
			return nil, fmt.Errorf("scan journal timestamps: %w", err)
		}
		// Iter208: the operator inspector must reject the same physical identity
		// corruption that the runtime reservation barrier rejects.
		if claimType != "text" || hashType != "text" || senderType != "text" {
			journalRows.Close()
			return nil, fmt.Errorf("non-text signed journal identity for claim %q", claimID)
		}
		if preparedType != "text" || (resolvedType != "text" && resolvedType != "null") {
			journalRows.Close()
			return nil, fmt.Errorf("non-text journal timestamps for claim %q", claimID)
		}
		preparedTime, err := time.Parse(time.RFC3339Nano, prepared)
		if err != nil {
			journalRows.Close()
			return nil, fmt.Errorf("invalid journal preparation timestamp for claim %q: %w", claimID, err)
		}
		if resolved.Valid {
			resolvedTime, err := time.Parse(time.RFC3339Nano, resolved.String)
			if err != nil {
				journalRows.Close()
				return nil, fmt.Errorf("invalid journal resolution timestamp for claim %q: %w", claimID, err)
			}
			if resolvedTime.Before(preparedTime) {
				journalRows.Close()
				return nil, fmt.Errorf("journal resolution precedes preparation for claim %q", claimID)
			}
		}
	}
	if err := journalRows.Err(); err != nil {
		journalRows.Close()
		return nil, fmt.Errorf("iterate journal timestamps: %w", err)
	}
	if err := journalRows.Close(); err != nil {
		return nil, fmt.Errorf("close journal timestamps: %w", err)
	}
	err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts
	 WHERE resolved_at IS NULL GROUP BY claim_id HAVING COUNT(*) > 1
	 ORDER BY claim_id LIMIT 1`).Scan(&corruptClaim)
	if err == nil {
		return nil, fmt.Errorf("multiple unresolved signed attempts for claim %q", corruptClaim)
	}
	if err != sql.ErrNoRows {
		return nil, fmt.Errorf("inspect signed journal uniqueness: %w", err)
	}
	rows, err := tx.QueryContext(ctx, `SELECT r.id, r.created_at, r.updated_at, typeof(r.id), typeof(r.created_at), typeof(r.updated_at),
 r.address, r.amount_wei, r.retry_count, typeof(r.address), typeof(r.amount_wei), typeof(r.retry_count),
 (SELECT COUNT(*) FROM signed_transaction_attempts a WHERE a.claim_id=r.id),
 (SELECT COUNT(*) FROM signed_transaction_attempts a WHERE a.claim_id=r.id AND a.resolved_at IS NULL)
 FROM requests r WHERE r.status='sending' ORDER BY r.id ASC`)
	if err != nil {
		return nil, fmt.Errorf("query sending evidence: %w", err)
	}
	result := make([]SendingRecoveryEvidence, 0)
	for rows.Next() {
		var item SendingRecoveryEvidence
		var created, timestamp, idType, createdType, updatedType string
		var recipient, recipientType, amount, amountType, retryType string
		var retryCount int64
		if err := rows.Scan(&item.ClaimID, &created, &timestamp, &idType, &createdType, &updatedType, &recipient, &amount, &retryCount, &recipientType, &amountType, &retryType, &item.SignedAttemptCount, &item.UnresolvedSignedAttemptCount); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan sending evidence: %w", err)
		}
		if strings.TrimSpace(item.ClaimID) == "" || strings.TrimSpace(item.ClaimID) != item.ClaimID || item.SignedAttemptCount < 0 || item.UnresolvedSignedAttemptCount < 0 || item.UnresolvedSignedAttemptCount > item.SignedAttemptCount {
			rows.Close()
			return nil, fmt.Errorf("invalid sending evidence metadata")
		}
		// Iter1066: unsigned sending reservations have no historical journal
		// parent to validate. Their recipient must nevertheless be a canonical
		// TEXT EVM address before worker startup or operator triage.
		if recipientType != "text" || !common.IsHexAddress(recipient) || strings.TrimSpace(recipient) != recipient {
			rows.Close()
			return nil, fmt.Errorf("invalid sending reservation recipient for claim %q", item.ClaimID)
		}
		// Iter1057: the operator and worker recovery preflight must reject
		// malformed payout reservation values in the same committed snapshot
		// used to classify journal evidence. An invalid unsigned reservation
		// cannot be silently classified as safe for recovery.
		parsedAmount, validAmount := new(big.Int).SetString(amount, 10)
		if amountType != "text" || !validAmount || parsedAmount.Sign() <= 0 ||
			retryType != "integer" || retryCount < 0 {
			rows.Close()
			return nil, fmt.Errorf("invalid sending reservation amount or retry count for claim %q", item.ClaimID)
		}
		// Iter211: do not classify an active reservation whose SQLite identity
		// or clock fields have been replaced with binary values. Check the
		// complete reservation chronology, not only updated_at.
		if idType != "text" || createdType != "text" || updatedType != "text" {
			rows.Close()
			return nil, fmt.Errorf("non-text sending reservation identity or timestamps for claim %q", item.ClaimID)
		}
		createdAt, parseErr := time.Parse(time.RFC3339Nano, created)
		if parseErr != nil {
			rows.Close()
			return nil, fmt.Errorf("invalid sending creation timestamp for claim %q: %w", item.ClaimID, parseErr)
		}
		item.UpdatedAt, err = time.Parse(time.RFC3339Nano, timestamp)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("invalid sending evidence timestamp: %w", err)
		}
		if item.UpdatedAt.Before(createdAt) {
			rows.Close()
			return nil, fmt.Errorf("sending reservation update precedes creation for claim %q", item.ClaimID)
		}
		switch {
		case item.UnresolvedSignedAttemptCount > 0:
			item.Classification = SendingUnresolvedJournal
		case item.SignedAttemptCount > 0:
			item.Classification = SendingResolvedJournal
		default:
			item.Classification = SendingNoJournal
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate sending evidence: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("close sending evidence: %w", err)
	}
	// Iter1059: SQLite julianday rounds sub-millisecond instants. Operator
	// triage and worker preflight must use the exact parsed RFC3339Nano
	// chronology, with stable claim-ID ties, not an approximate SQL order.
	sort.Slice(result, func(i, j int) bool {
		if result[i].UpdatedAt.Equal(result[j].UpdatedAt) {
			return result[i].ClaimID < result[j].ClaimID
		}
		return result[i].UpdatedAt.Before(result[j].UpdatedAt)
	})
	// Iter223-226: expose the exact hash/chain/sender/nonce coordinates
	// needed for a future RPC reconciliation, without returning signed bytes.
	// Query inside the SAME snapshot as the classification; do not confuse
	// this evidence with authorization to retry or release a payout.
	for i := range result {
		item := &result[i]
		if item.UnresolvedSignedAttemptCount == 0 {
			continue
		}
		if item.UnresolvedSignedAttemptCount != 1 {
			return nil, fmt.Errorf("ambiguous unresolved journal count for claim %q", item.ClaimID)
		}
		var ref UnresolvedPayoutReference
		var prepared string
		err := tx.QueryRowContext(ctx, `SELECT tx_hash, sender_address, nonce, chain_id, prepared_at
		 FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, item.ClaimID).
			Scan(&ref.TxHash, &ref.SenderAddress, &ref.Nonce, &ref.ChainID, &prepared)
		if err != nil {
			return nil, fmt.Errorf("load unresolved payout reference for claim %q: %w", item.ClaimID, err)
		}
		ref.PreparedAt, err = time.Parse(time.RFC3339Nano, prepared)
		if err != nil {
			return nil, fmt.Errorf("parse unresolved payout reference for claim %q: %w", item.ClaimID, err)
		}
		item.UnresolvedAttempt = &ref
	}
	// Iter886: the preflight must compare sending reservations and unresolved
	// journal entries from the SAME read snapshot, not two separate calls.
	var snapshotUnresolved int
	if unresolvedCount != nil {
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&snapshotUnresolved); err != nil {
			return nil, fmt.Errorf("count unresolved journal in sending snapshot: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("finish sending inspection: %w", err)
	}
	if unresolvedCount != nil {
		*unresolvedCount = snapshotUnresolved
	}
	return result, nil
}
