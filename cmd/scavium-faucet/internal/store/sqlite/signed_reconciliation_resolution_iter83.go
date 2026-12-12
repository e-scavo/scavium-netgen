package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// ResolveConfirmedSignedAttempt atomically records a confirmed successful payout.
// The caller MUST first inspect the journal against the chain. Missing receipts,
// reverted receipts, and insufficient confirmations never authorize resolution.
// This method does not rebroadcast or permit retrying a payout.
func (s *Store) ResolveConfirmedSignedAttempt(ctx context.Context, claimID string, evidence chain.SignedAttemptInspection) error {
	// Iter754: a direct operator call must fail with an error, never panic.
	if s == nil || s.db == nil {
		return fmt.Errorf("signed resolution requires sqlite store")
	}
	if ctx == nil {
		return fmt.Errorf("signed resolution requires a context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !validReconciliationClaimIdentity3386(claimID) || !evidence.ReceiptFound || !evidence.Confirmed || evidence.Reverted || evidence.Hash == (common.Hash{}) || evidence.BlockHash == (common.Hash{}) || (evidence.Confirmations == 0 || evidence.Confirmations > math.MaxInt64) || evidence.BlockNumber == 0 || evidence.BlockNumber > math.MaxInt64 || (evidence.GasUsed < 21000 || evidence.GasUsed > math.MaxInt64) {
		return fmt.Errorf("confirmed on-chain evidence required")
	}
	dbTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer dbTx.Rollback()
	if err := resolveConfirmedSignedAttemptTx(ctx, dbTx, claimID, evidence); err != nil {
		return err
	}
	// Iter994: a canceled operator must not intentionally commit a terminal payout.
	if err := ctx.Err(); err != nil {
		return err
	}
	return dbTx.Commit()
}

// resolveConfirmedSignedAttemptTx is shared by legacy and fenced paths.
// The caller owns the write transaction and must commit only after success.
func resolveConfirmedSignedAttemptTx(ctx context.Context, dbTx *sql.Tx, claimID string, evidence chain.SignedAttemptInspection) error {
	// Iter1091: the shared helper is an internal transaction boundary, not
	// an alternate path around canonical receipt validation. Reject absent,
	// reverted, or unconfirmed evidence before any journal/claim writes.
	if ctx == nil || dbTx == nil || !validReconciliationClaimIdentity3386(claimID) || !evidence.ReceiptFound || !evidence.Confirmed || evidence.Reverted || evidence.Hash == (common.Hash{}) || evidence.BlockHash == (common.Hash{}) {
		return errors.New("confirmed signed receipt evidence required")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Iter1090: enforce SQLite numeric bounds in the shared transactional
	// helper too; callers must not rely solely on their outer preflight.
	if evidence.Confirmations == 0 || evidence.Confirmations > math.MaxInt64 || evidence.BlockNumber == 0 || evidence.BlockNumber > math.MaxInt64 || (evidence.GasUsed < 21000 || evidence.GasUsed > math.MaxInt64) {
		return errors.New("signed resolution evidence exceeds SQLite bounds")
	}
	// Iter770: an ambiguous multi-row journal cannot authorize a terminal
	// transition. A single-row Scan would otherwise select an arbitrary entry.
	// Iter775: an aliased claim identity stored as BLOB must not escape the
	// journal cardinality or movement checks. SQLite compares BLOB and TEXT
	// differently, even when their bytes are identical. Reject these rows
	// before any terminal write rather than treating them as unrelated claims.
	for _, check := range []struct{ table, column string }{
		{"requests", "id"},
		{"signed_transaction_attempts", "claim_id"},
		{"transactions", "request_id"},
	} {
		var malformed int64
		query := "SELECT COUNT(*) FROM " + check.table + " WHERE CAST(" + check.column + " AS TEXT)=? AND typeof(" + check.column + ")!='text'"
		if err := dbTx.QueryRowContext(ctx, query, claimID).Scan(&malformed); err != nil {
			return fmt.Errorf("inspect %s claim identity storage: %w", check.table, err)
		}
		if malformed != 0 {
			return fmt.Errorf("malformed %s claim identity storage for %q", check.table, claimID)
		}
	}
	// Iter776: the selected journal's physical storage types must be valid;
	// sql.Scan can coerce BLOB bytes into strings and hide corruption.
	var malformedSelected int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
		WHERE claim_id=? AND resolved_at IS NULL AND
		(typeof(tx_hash)!='text' OR typeof(signed_tx)!='blob' OR
		 typeof(nonce)!='integer' OR typeof(sender_address)!='text' OR
		 typeof(chain_id)!='integer' OR typeof(prepared_at)!='text')`, claimID).Scan(&malformedSelected); err != nil {
		return fmt.Errorf("inspect selected signed journal storage: %w", err)
	}
	if malformedSelected != 0 {
		return fmt.Errorf("malformed selected signed journal storage for %q", claimID)
	}
	// Iter927: a resolved journal row for the same claim is not harmless
	// history. One unresolved row alongside an earlier resolved row can
	// otherwise authorize a second terminal payout. Count every row, not
	// just the unresolved subset, inside this write transaction.
	var allAttemptCount int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
		WHERE CAST(claim_id AS TEXT)=?`, claimID).Scan(&allAttemptCount); err != nil {
		return fmt.Errorf("inspect complete signed journal cardinality: %w", err)
	}
	if allAttemptCount != 1 {
		return fmt.Errorf("claim %q has %d total signed attempts; expected exactly one: %w", claimID, allAttemptCount, ErrUnresolvedSignedTransaction)
	}
	// Iter927: historical transaction rows belonging to this claim must
	// never be invisible because request_id was stored as BLOB. Even if
	// the regular TEXT lookup finds no row, this identity is already used.
	var allPayoutCount int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions
		WHERE CAST(request_id AS TEXT)=?`, claimID).Scan(&allPayoutCount); err != nil {
		return fmt.Errorf("inspect complete historical payout cardinality: %w", err)
	}
	if allPayoutCount != 0 {
		return fmt.Errorf("claim %q already has %d historical payout transactions", claimID, allPayoutCount)
	}
	var unresolvedCount int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&unresolvedCount); err != nil {
		return fmt.Errorf("count unresolved signed attempts: %w", err)
	}
	if unresolvedCount != 1 {
		return fmt.Errorf("expected exactly one unresolved signed attempt for claim %q, found %d: %w", claimID, unresolvedCount, ErrUnresolvedSignedTransaction)
	}
	var hashString, senderString string
	var signed []byte
	var nonce, chainID int64
	err := dbTx.QueryRowContext(ctx, `SELECT tx_hash, signed_tx, nonce, sender_address, chain_id FROM signed_transaction_attempts WHERE claim_id = ? AND resolved_at IS NULL`, claimID).Scan(&hashString, &signed, &nonce, &senderString, &chainID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUnresolvedSignedTransaction
	}
	if err != nil {
		return err
	}
	if !common.IsHexAddress(senderString) || len(hashString) != 66 || !strings.HasPrefix(hashString, "0x") || !isHexString(hashString[2:]) || common.HexToHash(hashString) != evidence.Hash || nonce < 0 || chainID <= 0 {
		return fmt.Errorf("journal evidence mismatch")
	}
	var signedTx types.Transaction
	if err := signedTx.UnmarshalBinary(signed); err != nil {
		return fmt.Errorf("decode journal transaction: %w", err)
	}
	if signedTx.Hash() != evidence.Hash || signedTx.Nonce() != uint64(nonce) || !signedTx.Protected() || signedTx.ChainId().Cmp(big.NewInt(chainID)) != 0 {
		return fmt.Errorf("journal transaction integrity mismatch")
	}
	// Iter1097: the fixed 21000 floor is insufficient for calldata. Even
	// with post-Istanbul discounted nonzero bytes, a receipt cannot use less
	// than the base transaction cost plus calldata intrinsic gas. This lower
	// bound deliberately excludes fork-dependent surcharges (access lists,
	// initcode), so it cannot reject a valid receipt merely because a chain
	// uses an older or newer gas schedule.
	intrinsic := uint64(21000)
	for _, b := range signedTx.Data() {
		charge := uint64(16)
		if b == 0 {
			charge = 4
		}
		if intrinsic > math.MaxUint64-charge {
			return fmt.Errorf("signed calldata intrinsic gas overflow")
		}
		intrinsic += charge
	}
	// Iter1099: contract creation has a larger mandatory intrinsic base
	// under Homestead and later. A signed creation receipt cannot consume
	// only the transfer base, even if its calldata is empty.
	if signedTx.To() == nil {
		intrinsic += 32000
	}
	// Iter1100: EIP-2930/EIP-1559 access lists carry mandatory intrinsic
	// charges independently of calldata. Check overflow before each sum.
	for _, tuple := range signedTx.AccessList() {
		if intrinsic > math.MaxUint64-2400 {
			return fmt.Errorf("signed access-list intrinsic gas overflow")
		}
		intrinsic += 2400
		for range tuple.StorageKeys {
			if intrinsic > math.MaxUint64-1900 {
				return fmt.Errorf("signed access-list intrinsic gas overflow")
			}
			intrinsic += 1900
		}
	}
	if evidence.GasUsed < intrinsic {
		return fmt.Errorf("receipt gas usage below signed calldata intrinsic gas")
	}
	// Iter764: the receipt cannot consume more gas than the signed envelope
	// authorized. Reject impossible receipt evidence before any state change.
	if evidence.GasUsed > signedTx.Gas() {
		return fmt.Errorf("receipt gas usage exceeds signed transaction gas limit")
	}
	recovered, err := types.Sender(types.LatestSignerForChainID(signedTx.ChainId()), &signedTx)
	if err != nil || recovered != common.HexToAddress(senderString) {
		return fmt.Errorf("journal signer integrity mismatch: %v", err)
	}
	// Iter928: preserve corruption-specific and resolved-history diagnostics
	// before the generic collision barrier. All checks remain fail-closed
	// inside the same write transaction.
	var malformedJournalAlias int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
        WHERE CAST(claim_id AS TEXT) <> ? AND
        LOWER(CAST(tx_hash AS TEXT))=LOWER(?) AND typeof(tx_hash)!='text'`,
		claimID, hashString).Scan(&malformedJournalAlias); err != nil {
		return fmt.Errorf("inspect malformed historical journal hashes: %w", err)
	}
	if malformedJournalAlias != 0 {
		return fmt.Errorf("malformed historical signed journal hash collision (%d rows)", malformedJournalAlias)
	}
	var resolvedJournalCollision int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
        WHERE CAST(claim_id AS TEXT) <> ? AND resolved_at IS NOT NULL AND
        (LOWER(CAST(tx_hash AS TEXT))=LOWER(?) OR
         (CAST(chain_id AS TEXT)=? AND CAST(nonce AS TEXT)=? AND
          LOWER(CAST(sender_address AS TEXT))=LOWER(?)))`,
		claimID, hashString, fmt.Sprint(chainID), fmt.Sprint(nonce), senderString).Scan(&resolvedJournalCollision); err != nil {
		return fmt.Errorf("inspect resolved historical journal collisions: %w", err)
	}
	if resolvedJournalCollision != 0 {
		return fmt.Errorf("signed journal contains %d conflicting resolved historical attempts", resolvedJournalCollision)
	}
	// Iter926: compare the *physical* journal identities for all claims and
	// both resolved and unresolved attempts. SQLite LOWER() comparisons can
	// silently skip BLOB identities; CAST exposes their bytes, while typeof()
	// prevents treating a malformed row as authoritative evidence. Do not
	// exclude malformed rows by status: resolved transfers cannot be reused.
	var journalCollisions int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
		WHERE CAST(claim_id AS TEXT) <> ? AND
		(LOWER(CAST(tx_hash AS TEXT)) = LOWER(?) OR
		 (CAST(chain_id AS TEXT) = ? AND CAST(nonce AS TEXT) = ?
		  AND LOWER(CAST(sender_address AS TEXT)) = LOWER(?)))`,
		claimID, hashString, fmt.Sprint(chainID), fmt.Sprint(nonce), senderString).Scan(&journalCollisions); err != nil {
		return fmt.Errorf("inspect signed journal collisions: %w", err)
	}
	if journalCollisions != 0 {
		return fmt.Errorf("signed journal contains %d conflicting historical or unresolved attempts", journalCollisions)
	}
	// A malformed claim_id aliased to the selected claim must also be
	// rejected, including resolved rows that would otherwise evade the
	// unresolved-attempt cardinality check.
	var aliasedJournal int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
		WHERE CAST(claim_id AS TEXT)=? AND typeof(claim_id)!='text'`, claimID).Scan(&aliasedJournal); err != nil {
		return fmt.Errorf("inspect aliased signed journal identity: %w", err)
	}
	if aliasedJournal != 0 {
		return fmt.Errorf("malformed aliased signed journal identity")
	}
	// Iter773: the historical transactions table can likewise contain a
	// BLOB hash that would be invisible to LOWER(tx_hash) comparisons.
	var malformedHistory int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions
		WHERE request_id <> ? AND LOWER(CAST(tx_hash AS TEXT)) = LOWER(?)
		AND typeof(tx_hash) != 'text'`, claimID, hashString).Scan(&malformedHistory); err != nil {
		return fmt.Errorf("inspect historical payout storage types: %w", err)
	}
	if malformedHistory != 0 {
		return fmt.Errorf("signed transaction hash conflicts with %d malformed historical rows", malformedHistory)
	}
	// Iter758: prevent attributing the same mined transaction to a different
	// request, including already-terminal history. This is checked within the
	// same SQLite write transaction as the state transition.
	var historicalCollision int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions
		WHERE CAST(request_id AS TEXT) <> ? AND LOWER(CAST(tx_hash AS TEXT)) = LOWER(?)`,
		claimID, hashString).Scan(&historicalCollision); err != nil {
		return fmt.Errorf("inspect historical payout hash: %w", err)
	}
	if historicalCollision != 0 {
		return fmt.Errorf("signed transaction hash already attributed to %d other requests", historicalCollision)
	}
	// Iter755: refuse a second transaction row for the same claim before
	// changing request state. The transaction and journal remain untouched.
	var existing int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id = ?`, claimID).Scan(&existing); err != nil {
		return fmt.Errorf("inspect existing payout transactions: %w", err)
	}
	if existing != 0 {
		return fmt.Errorf("claim %q already has %d transaction rows", claimID, existing)
	}
	payout, settlementCtx, err := reconciledPayout6568(ctx, dbTx, claimID, &signedTx, evidence)
	if err != nil {
		return err
	}
	reservationBefore, err := unsignedReleaseIdentity2880(ctx, dbTx, claimID)
	if err != nil {
		return fmt.Errorf("snapshot recovered reservation: %w", err)
	}
	now := formatTime(time.Now().UTC())
	result, err := dbTx.ExecContext(ctx, `UPDATE requests SET status = 'confirmed', updated_at = ? WHERE id = ? AND status = 'sending'`, now, claimID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("claim %s not in sending state", claimID)
	}
	_, err = dbTx.ExecContext(ctx, `INSERT INTO transactions
    (request_id,tx_hash,from_address,to_address,token_id,token_symbol,token_type,token_address,token_decimals,value_wei,status,block_number,gas_used,created_at,updated_at)
    VALUES (?,?,?,?,?,?,?,?,?,?,'confirmed',?,?,?,?)`, claimID, payout.Hash.Hex(), payout.From.Hex(), payout.To.Hex(),
		payout.TokenID, payout.TokenSymbol, string(payout.TokenType), tokenAddressHex(payout.TokenAddress), payout.TokenDecimals,
		payout.ValueWei.String(), int64(evidence.BlockNumber), int64(evidence.GasUsed), now, now)
	if err != nil {
		return fmt.Errorf("persist reconciled transaction: %w", err)
	}
	result, err = dbTx.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at = ? WHERE claim_id = ? AND tx_hash = ? AND resolved_at IS NULL`, now, claimID, hashString)
	if err != nil {
		return err
	}
	affected, err = result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("journal resolution lost")
	}
	if err := settleOwnerGas6568(settlementCtx, dbTx, claimID); err != nil {
		return fmt.Errorf("settle recovered campaign gas: %w", err)
	}
	reservationAfter, err := unsignedReleaseIdentity2880(ctx, dbTx, claimID)
	if err != nil || reservationAfter != reservationBefore {
		return fmt.Errorf("recovered reservation identity changed during resolution")
	}
	if err := verifyReconciledPayout6568(ctx, dbTx, claimID, payout, &signedTx, evidence, now); err != nil {
		return err
	}
	return nil
}
