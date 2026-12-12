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

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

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
	// Iter2576: only ordinary value transfers and contract calls are faucet
	// payouts. EIP-4844 blob transactions carry a separate data-availability
	// commitment and EIP-7702 set-code transactions can change account code;
	// neither is authorized by a faucet reservation. Reject them before any
	// durable journal mutation, including otherwise valid signatures.
	switch signedTx.Type() {
	case types.LegacyTxType, types.AccessListTxType, types.DynamicFeeTxType:
	default:
		return fmt.Errorf("unsupported signed faucet payout transaction type %d", signedTx.Type())
	}
	// Iter2577: a dynamic-fee payout with a priority fee above its maximum
	// total fee cannot be included by an EVM node. Do not persist an
	// impossible signed attempt and block reconciliation indefinitely.
	if signedTx.Type() == types.DynamicFeeTxType && signedTx.GasTipCap().Cmp(signedTx.GasFeeCap()) > 0 {
		return fmt.Errorf("signed payout priority fee exceeds maximum fee")
	}
	// Iter2572: a faucet payout is a transfer to an existing recipient or
	// token contract, never an EVM contract deployment. A signed creation
	// transaction has no destination and must not enter the durable journal:
	// once broadcast, its gas/value cannot be attributed to the claim.
	// Iter2573: zero gas cannot execute either a native payout or an ERC-20
	// transfer. Reject it before persisting an ambiguous signed attempt.
	if signedTx.Gas() == 0 {
		return fmt.Errorf("signed payout has zero gas limit")
	}
	// Iter2574: an EVM transaction requires at least the intrinsic base gas.
	// A signed payload below 21,000 can never execute a payout, even if
	// its destination is non-nil and the journal hash/signature are valid.
	// Reject it before the durable journal creates an unresolved payout.
	if signedTx.Gas() < 21000 {
		return fmt.Errorf("signed payout gas limit below intrinsic transaction minimum")
	}
	if signedTx.To() == nil {
		return fmt.Errorf("signed payout cannot deploy a contract")
	}
	// Iter2669: a faucet payout must not burn funds or call the zero address.
	// Historical version-0 reservations still require a nonzero destination.
	if *signedTx.To() == (common.Address{}) {
		return fmt.Errorf("signed payout has zero recipient address")
	}
	// Iter2667: a zero-value transaction without calldata cannot pay either
	// native currency or an ERC20 token. Reject it even for legacy version-0
	// reservations, which lack the stronger versioned economic binding.
	// This check is intentionally before the journal transaction: persisting
	// a signed no-op would indefinitely block the faucet pending recovery.
	if signedTx.Value().Sign() == 0 && len(signedTx.Data()) == 0 {
		return fmt.Errorf("signed payout has neither native value nor token calldata")
	}
	// Iter2575: calldata and EIP-2930 access lists raise intrinsic gas above
	// the 21,000 base. Without this bound an otherwise valid signed ERC-20
	// journal entry can never execute, leaving an avoidable unresolved claim.
	// Subtract each mandatory cost from the available gas to avoid overflow.
	remainingGas := signedTx.Gas() - 21000
	for _, b := range signedTx.Data() {
		cost := uint64(16)
		if b == 0 {
			cost = 4
		}
		if remainingGas < cost {
			return fmt.Errorf("signed payout gas limit below calldata intrinsic minimum")
		}
		remainingGas -= cost
	}
	for _, entry := range signedTx.AccessList() {
		if remainingGas < 2400 {
			return fmt.Errorf("signed payout gas limit below access list intrinsic minimum")
		}
		remainingGas -= 2400
		for range entry.StorageKeys {
			if remainingGas < 1900 {
				return fmt.Errorf("signed payout gas limit below access list intrinsic minimum")
			}
			remainingGas -= 1900
		}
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
	// Iter1445: two historical claims cannot own the same signed payload.
	// Reject this corrupt state before a new payout is prepared, even if the
	// candidate has an unrelated hash/nonce. Do not alter diagnostic readers.
	if err := rejectDuplicateSignedHash1445(ctx, tx); err != nil {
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
	// Iter1443: a transaction hash identifies one exact signed EVM payload.
	// Historical rows can be resolved and therefore invisible to the
	// unresolved-journal gate. Even when their stored nonce or sender differs
	// (for example after legacy data damage), reusing their hash for another
	// claim must not be authorized. Keep this check in the INSERT transaction;
	// observational journal readers retain their established contracts.
	var journalHashOwner string
	err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts
		WHERE lower(CAST(tx_hash AS TEXT)) = lower(?) LIMIT 1`, hash.Hex()).Scan(&journalHashOwner)
	if err == nil {
		return fmt.Errorf("signed transaction hash already journaled for claim %s", journalHashOwner)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect signed journal hash history: %w", err)
	}
	// Iter1448: two historical transfer rows cannot assign one EVM hash to
	// distinct claims. SQLite's UNIQUE constraint is bytewise, so uppercase
	// variants may coexist. Do not authorize a new signature while this
	// historical ambiguity exists, even for an unrelated candidate hash.
	// This is an authorization gate, not a change to diagnostic readers.
	var firstTransferOwner, secondTransferOwner string
	err = tx.QueryRowContext(ctx, `SELECT a.request_id, b.request_id
		FROM transactions a JOIN transactions b ON a.rowid < b.rowid
		AND lower(CAST(a.tx_hash AS TEXT)) = lower(CAST(b.tx_hash AS TEXT))
		AND CAST(a.request_id AS TEXT) <> CAST(b.request_id AS TEXT)
		LIMIT 1`).Scan(&firstTransferOwner, &secondTransferOwner)
	if err == nil {
		return fmt.Errorf("historical transfer hash assigned to multiple claims %q and %q", firstTransferOwner, secondTransferOwner)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect duplicate historical transfer hashes: %w", err)
	}
	// Iter1450: the transfer ledger and signed journal must agree on who owns
	// a signed EVM hash. A legacy transfer can disagree with a resolved journal
	// without violating either table's individual UNIQUE constraints. Reject
	// new signatures while that cross-ledger ambiguity exists. The check shares
	// the write transaction and does not alter diagnostic readers.
	var ledgerOwner, signedOwner string
	err = tx.QueryRowContext(ctx, `SELECT CAST(t.request_id AS TEXT), CAST(j.claim_id AS TEXT)
		FROM transactions t JOIN signed_transaction_attempts j
		ON lower(CAST(t.tx_hash AS TEXT)) = lower(CAST(j.tx_hash AS TEXT))
		WHERE CAST(t.request_id AS TEXT) <> CAST(j.claim_id AS TEXT)
		LIMIT 1`).Scan(&ledgerOwner, &signedOwner)
	if err == nil {
		return fmt.Errorf("historical transfer and signed journal disagree on hash ownership: transfer claim %q, signed claim %q", ledgerOwner, signedOwner)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect cross-ledger hash ownership: %w", err)
	}
	// Iter1433: a historical transfer for this claim is itself durable payout
	// evidence, even when its signed journal was lost. The earlier journal-only
	// claim replay gate cannot cover legacy sent/confirmed transfer rows. Never
	// authorize a new signature for an already-paid claim merely because the
	// new hash differs. This read and the signed INSERT share one transaction.
	var priorTransfer int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE CAST(request_id AS TEXT) = ?`, claimID).Scan(&priorTransfer); err != nil {
		return fmt.Errorf("inspect claim historical payout: %w", err)
	}
	if priorTransfer != 0 {
		return fmt.Errorf("claim %s already has historical payout transfer", claimID)
	}
	// Iter1432: a previously recorded payout hash must not be signed for a
	// different claim, even if that historical transfer has no journal row.
	// Check in the same write transaction as INSERT to avoid a TOCTOU gap.
	// Hex hashes are case-insensitive; SQLite text equality is not.
	var historicalHashOwner string
	err = tx.QueryRowContext(ctx, `SELECT CAST(request_id AS TEXT) FROM transactions
		WHERE lower(CAST(tx_hash AS TEXT))=lower(?) AND CAST(request_id AS TEXT)<>?
		LIMIT 1`, hash.Hex(), claimID).Scan(&historicalHashOwner)
	if err == nil {
		return fmt.Errorf("signed transaction hash already attributed to historical claim %s", historicalHashOwner)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect historical transaction hash: %w", err)
	}
	// Iter2581: versioned reservations are created only by the new store INSERT
	// paths. A migration leaves every historical claim at version 0, regardless
	// of token_id; do not infer a security contract from legacy catalog fields.
	var reservationVersion int
	var tokenType, recipientText, amountText, contractText string
	reservationErr := tx.QueryRowContext(ctx, `SELECT signed_payout_reservation_version, COALESCE(token_type,''), address, amount_wei, COALESCE(token_address,'') FROM requests WHERE id=? AND status='sending'`, claimID).Scan(&reservationVersion, &tokenType, &recipientText, &amountText, &contractText)
	if reservationErr != nil {
		// Iter2626: a journal write must be tied to a live sending reservation.
		// The later INSERT also checks status, but reject missing authority here
		// before evaluating any version-dependent economic evidence. In particular,
		// sql.ErrNoRows is not a legacy version-0 reservation.
		return fmt.Errorf("read signed payout reservation: %w", reservationErr)
	}
	// Iter2627: version 0 is a historical compatibility contract, not a
	// substitute for an unknown or malformed future reservation version.
	// Only version 1 carries the canonical signed-economic binding below.
	if reservationVersion != 0 && reservationVersion != 1 {
		return fmt.Errorf("unsupported signed payout reservation version %d", reservationVersion)
	}
	if reservationVersion == 1 {
		if err := validateReservedSignedPayout2580(&signedTx, tokenType, recipientText, amountText, contractText); err != nil {
			return fmt.Errorf("signed payout contradicts versioned claim reservation: %w", err)
		}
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
	// Iter2460: a cancellation arriving after the INSERT must not be
	// converted into a durable signed-payout authorization. The journal
	// precedes RPC broadcast; rollback keeps the claim eligible for a
	// subsequent, independently fenced preparation.
	signedPrepareCheckpoint2460(ctx, "precommit")
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	// Iter2463: test-only crash boundary after durable commit but before
	// the caller observes success. A successor must treat the journal as
	// authoritative and must not prepare/broadcast a second transaction.
	signedPrepareCheckpoint2460(ctx, "postcommit")
	return nil
}

// signedPrepareCheckpoint2460 is an inert-by-default deterministic test hook.
// Production callers do not install this private context key.
type signedPrepareCheckpointKey2460 struct{}

func signedPrepareCheckpoint2460(ctx context.Context, stage string) {
	if hook, ok := ctx.Value(signedPrepareCheckpointKey2460{}).(func(string)); ok {
		hook(stage)
	}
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
	var hashString, senderString, preparedString, preparedType string
	var payload []byte
	var nonce, chainID int64
	var hashType, payloadType, nonceType, senderType, chainType string
	err = tx.QueryRowContext(ctx, `
		SELECT tx_hash, signed_tx, nonce, sender_address, chain_id, prepared_at, typeof(prepared_at),
		       typeof(tx_hash), typeof(signed_tx), typeof(nonce),
		       typeof(sender_address), typeof(chain_id)
		FROM signed_transaction_attempts
		WHERE claim_id = ? AND resolved_at IS NULL
	`, claimID).Scan(&hashString, &payload, &nonce, &senderString, &chainID, &preparedString, &preparedType,
		&hashType, &payloadType, &nonceType, &senderType, &chainType)
	if err != nil {
		return common.Hash{}, nil, err
	}
	if preparedType != "text" || hashType != "text" || payloadType != "blob" || nonceType != "integer" || senderType != "text" || chainType != "integer" ||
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
	// Iter1953: the cryptographic validator also authenticates the durable
	// preparation chronology. A direct lookup must hydrate it, exactly as
	// the bulk journal reader does; a zero-value time rejects valid payouts.
	a.PreparedAt, err = time.Parse(time.RFC3339Nano, preparedString)
	if err != nil {
		return common.Hash{}, nil, fmt.Errorf("invalid signed preparation timestamp for claim %q: %w", claimID, err)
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
          OR prepared_at <> trim(prepared_at) OR julianday(prepared_at) IS NULL)
        -- Iter1828: the canonical Go RFC3339Nano comparison below is the
        -- authoritative chronology check. SQLite julianday() rounds to
        -- milliseconds and cannot distinguish submillisecond inversions.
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
		// Iter1844: RFC3339Nano accepts year zero and pre-EVM dates.
		// Such values cannot be credible signed transaction evidence.
		if preparedAt.Year() < 2000 {
			return fmt.Errorf("signed journal has pre-EVM preparation timestamp for claim %q", claimID)
		}
		if resolved.Valid {
			resolvedAt, err := time.Parse(time.RFC3339Nano, resolved.String)
			if err != nil {
				return fmt.Errorf("signed journal has malformed resolution timestamp for claim %q: %w", claimID, err)
			}
			if resolvedAt.Year() < 2000 {
				return fmt.Errorf("signed journal has pre-EVM resolution timestamp for claim %q", claimID)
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

// rejectDuplicateSignedHash1445 is an authorization-only historical integrity
// gate. A pair of resolved rows can share a hash while having different
// sender/nonce metadata; nonce validation alone does not detect this. We keep
// observational readers unchanged for backward-compatible diagnostics.
func rejectDuplicateSignedHash1445(ctx context.Context, q signedResolutionQuerier878) error {
	var first, second string
	err := q.QueryRowContext(ctx, `SELECT a.claim_id, b.claim_id
        FROM signed_transaction_attempts AS a
        JOIN signed_transaction_attempts AS b ON a.rowid < b.rowid
          AND lower(CAST(a.tx_hash AS TEXT)) = lower(CAST(b.tx_hash AS TEXT))
        LIMIT 1`).Scan(&first, &second)
	if err == nil {
		return fmt.Errorf("signed journal has duplicate transaction hash history for claims %q and %q", first, second)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("inspect duplicate signed hash history: %w", err)
	}
	return nil
}

// validateAckSignedPayload2009 verifies that persisted signed bytes still bind
// the same immutable transaction, nonce, chain and signer at acknowledgement.
// This runs inside Ack's SQLite snapshot; a competing writer cannot replace
// evidence between validation and the status transition.
func validateAckSignedPayload2009(ctx context.Context, tx *sql.Tx, claimID, expectedHash string, evidence domain.Transaction) error {
	var payload []byte
	var nonce, chainID int64
	var senderText string
	if err := tx.QueryRowContext(ctx, `SELECT signed_tx, nonce, chain_id, sender_address FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&payload, &nonce, &chainID, &senderText); err != nil {
		return fmt.Errorf("%w: read signed payload: %v", ErrUnresolvedSignedTransaction, err)
	}
	var signedTx types.Transaction
	if err := signedTx.UnmarshalBinary(payload); err != nil {
		return fmt.Errorf("%w: malformed signed payload: %v", ErrUnresolvedSignedTransaction, err)
	}
	if nonce < 0 || chainID <= 0 || !strings.EqualFold(signedTx.Hash().Hex(), expectedHash) || signedTx.Nonce() != uint64(nonce) || signedTx.ChainId().Cmp(big.NewInt(chainID)) != 0 || !signedTx.Protected() {
		return fmt.Errorf("%w: signed payload identity mismatch", ErrUnresolvedSignedTransaction)
	}
	signer := types.LatestSignerForChainID(big.NewInt(chainID))
	recovered, err := types.Sender(signer, &signedTx)
	if err != nil || !strings.EqualFold(recovered.Hex(), senderText) {
		return fmt.Errorf("%w: signed payload sender mismatch", ErrUnresolvedSignedTransaction)
	}
	// Iter2023: a caller may supply optional transfer metadata with Ack. If it
	// does, never persist a contradictory sender, recipient or value beside a
	// cryptographically verified signed payload. Zero addresses and nil value
	// retain the established legacy hash-only acknowledgement contract.
	if evidence.From != (common.Address{}) && evidence.From != recovered {
		return fmt.Errorf("%w: acknowledgement sender differs from signed payload", ErrUnresolvedSignedTransaction)
	}
	// Iter6568: Transaction.To and ValueWei describe the economic payout.
	// For ERC20, the signed envelope instead targets the token contract with
	// native value zero. Comparing those representations rejected a valid
	// broadcast at ACK and fail-stopped the worker. Select the interpretation
	// from the durable reservation (never from caller-controlled ACK metadata)
	// and bind the exact canonical transfer calldata in this same snapshot.
	var assetType, assetTypeStorage string
	if err := tx.QueryRowContext(ctx, `SELECT token_type,typeof(token_type) FROM requests WHERE id=?`, claimID).Scan(&assetType, &assetTypeStorage); err != nil {
		return fmt.Errorf("%w: read acknowledgement asset: %v", ErrUnresolvedSignedTransaction, err)
	}
	if assetTypeStorage != "text" {
		return fmt.Errorf("%w: acknowledgement asset has invalid storage", ErrUnresolvedSignedTransaction)
	}
	if domain.TokenType(assetType) == domain.TokenTypeERC20 {
		return validateERC20AckPayout6568(ctx, tx, claimID, &signedTx, evidence)
	}
	if evidence.To != (common.Address{}) {
		to := signedTx.To()
		if to == nil || *to != evidence.To {
			return fmt.Errorf("%w: acknowledgement recipient differs from signed payload", ErrUnresolvedSignedTransaction)
		}
	}
	if evidence.ValueWei != nil && evidence.ValueWei.Cmp(signedTx.Value()) != 0 {
		return fmt.Errorf("%w: acknowledgement value differs from signed payload", ErrUnresolvedSignedTransaction)
	}
	return nil
}

// validateReservedSignedPayout2580 binds a catalog-backed reservation to the
// exact signed transfer, rather than relying on optional ACK metadata. ERC-20
// transfers must use the canonical 68-byte transfer(address,uint256) calldata.
func validateReservedSignedPayout2580(signed *types.Transaction, tokenType, recipientText, amountText, contractText string) error {
	if signed == nil || !common.IsHexAddress(recipientText) {
		return fmt.Errorf("invalid reserved recipient")
	}
	amount, ok := new(big.Int).SetString(amountText, 10)
	if !ok || amount.Sign() <= 0 || amount.BitLen() > 256 {
		return fmt.Errorf("invalid reserved amount")
	}
	recipient := common.HexToAddress(recipientText)
	to := signed.To()
	if to == nil {
		return fmt.Errorf("missing signed destination")
	}
	switch domain.TokenType(tokenType) {
	case domain.TokenTypeNative:
		if *to != recipient || signed.Value().Cmp(amount) != 0 || len(signed.Data()) != 0 {
			return fmt.Errorf("native destination, amount or calldata mismatch")
		}
	case domain.TokenTypeERC20:
		if !common.IsHexAddress(contractText) || *to != common.HexToAddress(contractText) || signed.Value().Sign() != 0 {
			return fmt.Errorf("ERC20 contract or native value mismatch")
		}
		data := signed.Data()
		if len(data) != 68 || data[0] != 0xa9 || data[1] != 0x05 || data[2] != 0x9c || data[3] != 0xbb {
			return fmt.Errorf("ERC20 transfer selector or length mismatch")
		}
		for _, b := range data[4:16] {
			if b != 0 {
				return fmt.Errorf("noncanonical ERC20 recipient encoding")
			}
		}
		if common.BytesToAddress(data[16:36]) != recipient || new(big.Int).SetBytes(data[36:68]).Cmp(amount) != 0 {
			return fmt.Errorf("ERC20 recipient or amount mismatch")
		}
	default:
		return fmt.Errorf("unsupported reserved token type %q", tokenType)
	}
	return nil
}
