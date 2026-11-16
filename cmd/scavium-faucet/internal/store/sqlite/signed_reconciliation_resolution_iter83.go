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

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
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
	if claimID == "" || !evidence.ReceiptFound || !evidence.Confirmed || evidence.Reverted || evidence.Hash == (common.Hash{}) || evidence.Confirmations == 0 || evidence.BlockNumber == 0 || evidence.BlockNumber > math.MaxInt64 || evidence.GasUsed > math.MaxInt64 {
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
	return dbTx.Commit()
}

// resolveConfirmedSignedAttemptTx is shared by legacy and fenced paths.
// The caller owns the write transaction and must commit only after success.
func resolveConfirmedSignedAttemptTx(ctx context.Context, dbTx *sql.Tx, claimID string, evidence chain.SignedAttemptInspection) error {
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
	// Iter764: the receipt cannot consume more gas than the signed envelope
	// authorized. Reject impossible receipt evidence before any state change.
	if evidence.GasUsed > signedTx.Gas() {
		return fmt.Errorf("receipt gas usage exceeds signed transaction gas limit")
	}
	recovered, err := types.Sender(types.LatestSignerForChainID(signedTx.ChainId()), &signedTx)
	if err != nil || recovered != common.HexToAddress(senderString) {
		return fmt.Errorf("journal signer integrity mismatch: %v", err)
	}
	// Iter772: SQLite compares BLOB and TEXT values in different storage
	// classes. A corrupt historical row can otherwise evade LOWER(tx_hash)
	// and sender equality, allowing the same EVM transfer to be attributed
	// twice. Inspect text representations and reject malformed storage types.
	var malformedJournal int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
		WHERE claim_id <> ? AND
		(LOWER(CAST(tx_hash AS TEXT)) = LOWER(?) OR
		 (chain_id = ? AND nonce = ? AND LOWER(CAST(sender_address AS TEXT)) = LOWER(?)))
		AND (typeof(tx_hash) != 'text' OR typeof(sender_address) != 'text' OR
		     typeof(chain_id) != 'integer' OR typeof(nonce) != 'integer')`,
		claimID, hashString, chainID, nonce, senderString).Scan(&malformedJournal); err != nil {
		return fmt.Errorf("inspect signed journal storage types: %w", err)
	}
	if malformedJournal != 0 {
		return fmt.Errorf("signed journal contains %d conflicting malformed storage rows", malformedJournal)
	}
	// Iter757: a direct resolution must not bypass the journal-wide collision
	// barrier. A conflicting unresolved claim can represent a different signed
	// transfer using the same hash or signer/chain/nonce. Reject it atomically
	// before changing request, transaction or journal state.
	var conflicting int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
		WHERE resolved_at IS NULL AND claim_id <> ? AND
		(LOWER(tx_hash) = LOWER(?) OR
		 (chain_id = ? AND nonce = ? AND LOWER(sender_address) = LOWER(?)))`,
		claimID, hashString, chainID, nonce, senderString).Scan(&conflicting); err != nil {
		return fmt.Errorf("inspect signed journal conflicts: %w", err)
	}
	if conflicting != 0 {
		return fmt.Errorf("signed journal has %d conflicting unresolved attempts", conflicting)
	}
	// Iter760: resolved journal rows are historical evidence too. A previous
	// resolution must never authorize a second claim with the same signed
	// transaction or the same signer/chain/nonce, even if its transaction row
	// was removed or damaged. Keep this barrier in the write transaction.
	var resolvedCollision int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts
		WHERE resolved_at IS NOT NULL AND claim_id <> ? AND
		(LOWER(tx_hash) = LOWER(?) OR
		 (chain_id = ? AND nonce = ? AND LOWER(sender_address) = LOWER(?)))`,
		claimID, hashString, chainID, nonce, senderString).Scan(&resolvedCollision); err != nil {
		return fmt.Errorf("inspect resolved journal conflicts: %w", err)
	}
	if resolvedCollision != 0 {
		return fmt.Errorf("signed journal has %d conflicting resolved attempts", resolvedCollision)
	}
	// Iter758: prevent attributing the same mined transaction to a different
	// request, including already-terminal history. This is checked within the
	// same SQLite write transaction as the state transition.
	var historicalCollision int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions
		WHERE request_id <> ? AND LOWER(tx_hash) = LOWER(?)`,
		claimID, hashString).Scan(&historicalCollision); err != nil {
		return fmt.Errorf("inspect historical payout hash: %w", err)
	}
	if historicalCollision != 0 {
		return fmt.Errorf("signed transaction hash already attributed to %d other requests", historicalCollision)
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
	// Iter755: refuse a second transaction row for the same claim before
	// changing request state. The transaction and journal remain untouched.
	var existing int64
	if err := dbTx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id = ?`, claimID).Scan(&existing); err != nil {
		return fmt.Errorf("inspect existing payout transactions: %w", err)
	}
	if existing != 0 {
		return fmt.Errorf("claim %q already has %d transaction rows", claimID, existing)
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
	to := ""
	if signedTx.To() != nil {
		to = signedTx.To().Hex()
	}
	_, err = dbTx.ExecContext(ctx, `INSERT INTO transactions (request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at) VALUES (?,?,?,?,?,'confirmed',?,?,?,?)`, claimID, evidence.Hash.Hex(), recovered.Hex(), to, signedTx.Value().String(), int64(evidence.BlockNumber), int64(evidence.GasUsed), now, now)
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
	return nil
}
