package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/core/types"

	"github.com/ethereum/go-ethereum/common"
)

// ErrUnresolvedSignedTransaction means a previously prepared transfer might
// have been submitted. Operator reconciliation is mandatory before proceeding.
var ErrUnresolvedSignedTransaction = errors.New("unresolved signed transaction requires reconciliation")

// PrepareSignedTransaction durably commits the exact signed bytes before the
// RPC broadcast. It refuses to prepare a second attempt while ANY previous
// attempt remains unresolved, including attempts from a prior process.
func (s *Store) PrepareSignedTransaction(ctx context.Context, claimID string, hash common.Hash, signed []byte, nonce uint64, sender common.Address, chainID int64) error {
	// Iter870: reject malformed callers before dereferencing the store or
	// opening a transaction. A cancelled caller must not persist evidence.
	if s == nil || s.db == nil || ctx == nil {
		return fmt.Errorf("signed transaction preparation requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(claimID) != claimID || claimID == "" || hash == (common.Hash{}) || len(signed) == 0 || sender == (common.Address{}) || chainID <= 0 || nonce > uint64(^uint64(0)>>1) {
		return fmt.Errorf("invalid signed transaction journal arguments")
	}
	// Reject inconsistent signed evidence before making it durable. Once a
	// journal entry exists, startup must fail closed until it is reconciled.
	var signedTx types.Transaction
	if err := signedTx.UnmarshalBinary(signed); err != nil {
		return fmt.Errorf("decode signed transaction for journal: %w", err)
	}
	if signedTx.Hash() != hash || signedTx.Nonce() != nonce || signedTx.ChainId().Cmp(big.NewInt(chainID)) != 0 || !signedTx.Protected() {
		return fmt.Errorf("signed transaction hash, nonce or protected chain ID mismatch")
	}
	recovered, err := types.Sender(types.LatestSignerForChainID(big.NewInt(chainID)), &signedTx)
	if err != nil || recovered != sender {
		return fmt.Errorf("signed transaction sender mismatch or invalid signature: %v", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Iter871: preparing durable signed bytes is a payout mutation.
	// Respect the same reconciliation fence as dequeue in this transaction.
	if err := rejectLiveReconciliationFence356(ctx, tx); err != nil {
		return fmt.Errorf("signed preparation blocked by reconciliation fence: %w", err)
	}
	// Iter880: unresolved journal rows must have valid preparation timestamps.
	// Otherwise restart/reconciliation ordering can conceal ambiguous evidence.
	if err := rejectMalformedUnresolvedPreparation880(ctx, tx); err != nil {
		return err
	}
	// Iter878: a non-NULL but corrupt resolution timestamp is not evidence
	// that a previously signed payout was safely reconciled. Fail closed.
	if err := rejectMalformedSignedResolution878(ctx, tx); err != nil {
		return err
	}
	var existingID string
	err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts WHERE resolved_at IS NULL LIMIT 1`).Scan(&existingID)
	if err == nil {
		return fmt.Errorf("%w: claim %s", ErrUnresolvedSignedTransaction, existingID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// Iter870: a resolved attempt for this same claim is still evidence of
	// a previous payout. Never permit a second signature for that claim.
	var previous int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id = ?`, claimID).Scan(&previous); err != nil {
		return fmt.Errorf("inspect claim signed history: %w", err)
	}
	if previous != 0 {
		return fmt.Errorf("claim %s already has signed payout history", claimID)
	}
	if err := rejectMalformedSignedHistoricalIdentity883(ctx, tx); err != nil {
		return err
	}
	if err := rejectDuplicateSignedNonce884(ctx, tx); err != nil {
		return err
	}
	// Iter872: a resolved journal row still consumes its sender/chain nonce.
	// A different claim must not prepare a conflicting transaction with it.
	var nonceOwner string
	err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts WHERE chain_id = ? AND nonce = ? AND lower(sender_address) = lower(?) LIMIT 1`, chainID, int64(nonce), sender.Hex()).Scan(&nonceOwner)
	if err == nil {
		return fmt.Errorf("signed nonce %d already journaled for claim %s", nonce, nonceOwner)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect signed nonce history: %w", err)
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id, tx_hash, signed_tx, nonce, sender_address, chain_id, prepared_at) SELECT id, ?, ?, ?, ?, ?, ? FROM requests WHERE id = ? AND status = 'sending'`, hash.Hex(), signed, int64(nonce), sender.Hex(), chainID, formatTime(time.Now().UTC()), claimID)
	if err != nil {
		return fmt.Errorf("prepare signed attempt: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("claim %s is not reserved for sending", claimID)
	}
	return tx.Commit()
}

// UnresolvedSignedTransactionCount supports fail-closed startup validation.
func (s *Store) UnresolvedSignedTransactionCount(ctx context.Context) (int, error) {
	// Iter449: do not panic during startup diagnostics on an absent store.
	if s == nil || s.db == nil {
		return 0, fmt.Errorf("signed journal count requires sqlite store")
	}
	if ctx == nil {
		return 0, fmt.Errorf("signed journal count requires context")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return 0, fmt.Errorf("begin signed count snapshot: %w", err)
	}
	defer tx.Rollback()
	if err := rejectMalformedSignedResolution878(ctx, tx); err != nil {
		return 0, err
	}
	if err := rejectMalformedUnresolvedPreparation880(ctx, tx); err != nil {
		return 0, err
	}
	if err := rejectMalformedSignedHistoricalIdentity883(ctx, tx); err != nil {
		return 0, err
	}
	if err := rejectDuplicateSignedNonce884(ctx, tx); err != nil {
		return 0, err
	}
	var count int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&count)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return count, nil
}

// SignedTransactionAttempt returns the durable signed bytes for an operator
// reconciliation process; it NEVER automatically resubmits them.
// SignedTransactionAttempt returns cryptographically checked, unresolved signed
// bytes. A valid-looking stored hash alone is not sufficient recovery evidence.
// The read is observational only: it never broadcasts or resolves the attempt.
func (s *Store) SignedTransactionAttempt(ctx context.Context, claimID string) (common.Hash, []byte, error) {
	if s == nil || s.db == nil || ctx == nil || claimID == "" || strings.TrimSpace(claimID) != claimID {
		return common.Hash{}, nil, fmt.Errorf("signed attempt lookup requires store, context and claim ID")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return common.Hash{}, nil, fmt.Errorf("begin signed lookup snapshot: %w", err)
	}
	defer tx.Rollback()
	if err := rejectMalformedUnresolvedPreparation880(ctx, tx); err != nil {
		return common.Hash{}, nil, err
	}
	// Iter881: a corrupt resolved row makes journal recovery evidence unsafe.
	if err := rejectMalformedSignedResolution878(ctx, tx); err != nil {
		return common.Hash{}, nil, err
	}
	if err := rejectMalformedSignedHistoricalIdentity883(ctx, tx); err != nil {
		return common.Hash{}, nil, err
	}
	if err := rejectDuplicateSignedNonce884(ctx, tx); err != nil {
		return common.Hash{}, nil, err
	}
	var hashString, senderString string
	var payload []byte
	var nonce, chainID int64
	var hashType, payloadType, nonceType, senderType, chainType string
	err = tx.QueryRowContext(ctx, `
		SELECT tx_hash, signed_tx, nonce, sender_address, chain_id,
		       typeof(tx_hash), typeof(signed_tx), typeof(nonce),
		       typeof(sender_address), typeof(chain_id)
		FROM signed_transaction_attempts
		WHERE claim_id = ? AND resolved_at IS NULL
	`, claimID).Scan(&hashString, &payload, &nonce, &senderString, &chainID,
		&hashType, &payloadType, &nonceType, &senderType, &chainType)
	if err != nil {
		return common.Hash{}, nil, err
	}
	if hashType != "text" || payloadType != "blob" || nonceType != "integer" || senderType != "text" || chainType != "integer" ||
		len(hashString) != 66 || !strings.HasPrefix(hashString, "0x") || !isHexString(hashString[2:]) ||
		!common.IsHexAddress(senderString) || nonce < 0 || chainID <= 0 || len(payload) == 0 {
		return common.Hash{}, nil, fmt.Errorf("invalid stored signed attempt metadata for claim %q", claimID)
	}
	a := UnresolvedSignedAttempt{
		ClaimID: claimID,
		Hash:    common.HexToHash(hashString),
		Signed:  payload,
		Nonce:   uint64(nonce),
		Sender:  common.HexToAddress(senderString),
		ChainID: chainID,
	}
	if a.Hash == (common.Hash{}) || a.Sender == (common.Address{}) {
		return common.Hash{}, nil, fmt.Errorf("invalid stored signed attempt identity for claim %q", claimID)
	}
	if err := validateStoredSignedAttempt(a); err != nil {
		return common.Hash{}, nil, fmt.Errorf("invalid stored signed attempt for claim %q: %w", claimID, err)
	}
	if err := tx.Commit(); err != nil {
		return common.Hash{}, nil, fmt.Errorf("finish signed lookup snapshot: %w", err)
	}
	return a.Hash, append([]byte(nil), a.Signed...), nil
}

// signedResolutionQuerier878 accepts both *sql.DB and *sql.Tx, preserving the
// preparation transaction's consistent view of reconciliation evidence.
type signedResolutionQuerier878 interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func rejectMalformedSignedResolution878(ctx context.Context, q signedResolutionQuerier878) error {
	var claimID string
	err := q.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts
		WHERE resolved_at IS NOT NULL AND
		 (typeof(resolved_at) <> 'text' OR trim(resolved_at) = ''
		  OR resolved_at <> trim(resolved_at) OR julianday(resolved_at) IS NULL
          OR typeof(prepared_at) <> 'text' OR trim(prepared_at) = ''
          OR prepared_at <> trim(prepared_at) OR julianday(prepared_at) IS NULL
          OR julianday(resolved_at) < julianday(prepared_at))
		LIMIT 1`).Scan(&claimID)
	if err == nil {
		return fmt.Errorf("signed journal has malformed resolution timestamp for claim %q", claimID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect signed journal resolution history: %w", err)
	}
	return rejectNonCanonicalSignedTimestamps896(ctx, q)
}

// rejectNonCanonicalSignedTimestamps896 closes the gap between SQLite's permissive
// julianday parser and the RFC3339Nano timestamps emitted by the store.
// For example, SQLite accepts February 30 and date-only strings. Recovery
// must never use those values as durable chronological evidence.
func rejectNonCanonicalSignedTimestamps896(ctx context.Context, q signedResolutionQuerier878) error {
	rows, err := q.QueryContext(ctx, `SELECT claim_id, prepared_at, resolved_at FROM signed_transaction_attempts`)
	if err != nil {
		return fmt.Errorf("read signed journal timestamps: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var claimID string
		var prepared string
		var resolved sql.NullString
		if err := rows.Scan(&claimID, &prepared, &resolved); err != nil {
			return fmt.Errorf("scan signed journal timestamps: %w", err)
		}
		preparedAt, err := time.Parse(time.RFC3339Nano, prepared)
		if err != nil {
			return fmt.Errorf("signed journal has malformed preparation timestamp for claim %q: %w", claimID, err)
		}
		if resolved.Valid {
			resolvedAt, err := time.Parse(time.RFC3339Nano, resolved.String)
			if err != nil {
				return fmt.Errorf("signed journal has malformed resolution timestamp for claim %q: %w", claimID, err)
			}
			if resolvedAt.Before(preparedAt) {
				return fmt.Errorf("signed journal has malformed resolution chronology for claim %q", claimID)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate signed journal timestamps: %w", err)
	}
	return nil
}

// rejectMalformedUnresolvedPreparation880 protects startup, signing and
// read-only recovery against journal entries with ambiguous preparation time.
// A malformed row is never equivalent to a missing signed attempt.
func rejectMalformedUnresolvedPreparation880(ctx context.Context, q signedResolutionQuerier878) error {
	var claimID string
	err := q.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts
		WHERE resolved_at IS NULL AND
		 (typeof(prepared_at) <> 'text' OR trim(prepared_at) = ''
		  OR prepared_at <> trim(prepared_at) OR julianday(prepared_at) IS NULL)
		LIMIT 1`).Scan(&claimID)
	if err == nil {
		return fmt.Errorf("signed journal has malformed unresolved preparation timestamp for claim %q", claimID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect unresolved signed preparation history: %w", err)
	}
	return nil
}

// rejectMalformedSignedHistoricalIdentity883 makes the journal inventory fail
// closed on corrupt historical identities, including already-resolved rows.
// All recovery readers and payout preparation use the same snapshot-scoped gate.
func rejectMalformedSignedHistoricalIdentity883(ctx context.Context, q signedResolutionQuerier878) error {
	// Iter873: malformed historical journal identity cannot be treated as
	// permission to issue a fresh payout. A damaged sender/chain/nonce can
	// defeat the equality check below, so fail closed pending reconciliation.
	var malformedClaim string
	err := q.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts
		WHERE typeof(claim_id) <> 'text' OR length(trim(claim_id)) = 0
		   OR claim_id <> trim(claim_id)
		   OR typeof(chain_id) <> 'integer' OR chain_id <= 0
		   OR typeof(nonce) <> 'integer' OR nonce < 0
		   OR typeof(sender_address) <> 'text'
		   OR length(sender_address) <> 42
		   OR substr(sender_address,1,2) NOT IN ('0x','0X')
		   OR substr(sender_address,3) GLOB '*[^0-9a-fA-F]*'
		   OR lower(sender_address) = '0x0000000000000000000000000000000000000000'
		LIMIT 1`).Scan(&malformedClaim)
	if err == nil {
		return fmt.Errorf("signed journal has malformed historical identity for claim %s", malformedClaim)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect signed journal historical identity: %w", err)
	}
	return nil
}

// rejectDuplicateSignedNonce884 detects contradictory historical evidence, even
// when both attempts are marked resolved. A nonce is unique per chain/sender;
// silently picking one row could make recovery approve a second payout.
// Call only after the historical identity gate validates storage classes.
func rejectDuplicateSignedNonce884(ctx context.Context, q signedResolutionQuerier878) error {
	var first, second string
	err := q.QueryRowContext(ctx, `SELECT a.claim_id, b.claim_id
        FROM signed_transaction_attempts AS a
        JOIN signed_transaction_attempts AS b ON a.rowid < b.rowid
          AND a.chain_id = b.chain_id AND a.nonce = b.nonce
          AND lower(a.sender_address) = lower(b.sender_address)
        LIMIT 1`).Scan(&first, &second)
	if err == nil {
		return fmt.Errorf("signed journal has duplicate sender/chain nonce history for claims %q and %q", first, second)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect duplicate signed nonce history: %w", err)
	}
	return nil
}
