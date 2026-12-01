package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"math/big"

	"github.com/ethereum/go-ethereum/core/types"

	"github.com/ethereum/go-ethereum/common"
)

// UnresolvedSignedAttempt is immutable evidence for a read-only reconciliation
// pass. The raw signed bytes are never rebroadcast by this API.
type UnresolvedSignedAttempt struct {
	ClaimID    string
	Hash       common.Hash
	Signed     []byte
	Nonce      uint64
	Sender     common.Address
	ChainID    int64
	PreparedAt time.Time
}

// ListUnresolvedSignedAttempts enumerates durable attempts in deterministic
// order. Corrupt records are errors, never treated as absent transactions.
func (s *Store) ListUnresolvedSignedAttempts(ctx context.Context) ([]UnresolvedSignedAttempt, error) {
	return s.listUnresolvedSignedAttemptsLimited323(ctx, 0)
}

// listUnresolvedSignedAttemptsLimited323 reads at most limit records when limit > 0.
// Batch callers request maxClaims+1 to detect overflow before any RPC or writes.
func (s *Store) listUnresolvedSignedAttemptsLimited323(ctx context.Context, limit int) ([]UnresolvedSignedAttempt, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("signed attempt listing requires initialized sqlite store")
	}
	if ctx == nil {
		return nil, fmt.Errorf("signed attempt listing requires context")
	}
	if limit < 0 {
		// Iter2341: a negative batch bound is a caller error, not a request
		// for an unbounded recovery scan. Fail before acquiring a snapshot.
		return nil, fmt.Errorf("signed recovery snapshot limit must not be negative: %d", limit)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("begin signed recovery snapshot: %w", err)
	}
	defer tx.Rollback()
	if err := rejectMalformedUnresolvedPreparation880(ctx, tx); err != nil {
		return nil, err
	}
	// Iter881: recovery must not silently ignore corrupt resolved history.
	if err := rejectMalformedSignedResolution878(ctx, tx); err != nil {
		return nil, err
	}
	if err := rejectMalformedSignedHistoricalIdentity883(ctx, tx); err != nil {
		return nil, err
	}
	if err := rejectDuplicateSignedNonce884(ctx, tx); err != nil {
		return nil, err
	}
	// Iter1835: fractional seconds are compared as zero-padded decimal text,
	// not SQLite REAL (which collapses adjacent nanoseconds). The preceding
	// unixepoch expression normalizes timezone offsets and whole seconds.
	query := `SELECT claim_id, tx_hash, signed_tx, nonce, sender_address, chain_id, prepared_at, typeof(prepared_at), typeof(claim_id), typeof(tx_hash), typeof(signed_tx), typeof(nonce), typeof(sender_address), typeof(chain_id) FROM signed_transaction_attempts WHERE resolved_at IS NULL ORDER BY unixepoch(substr(prepared_at, 1, 19) || CASE WHEN substr(prepared_at, -1) = 'Z' THEN 'Z' ELSE substr(prepared_at, -6) END) ASC, CASE WHEN instr(prepared_at, '.') = 0 THEN '000000000' ELSE substr(substr(prepared_at, instr(prepared_at, '.') + 1, length(prepared_at) - instr(prepared_at, '.') - CASE WHEN substr(prepared_at, -1) = 'Z' THEN 1 ELSE 6 END) || '000000000', 1, 9) END ASC, claim_id ASC`
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list signed attempts: %w", err)
	}
	defer rows.Close()
	var result []UnresolvedSignedAttempt
	for rows.Next() {
		var a UnresolvedSignedAttempt
		var hash, sender, prepared, preparedType string
		var nonce int64
		var claimType, hashType, signedType, nonceType, senderType, chainType string
		if err := rows.Scan(&a.ClaimID, &hash, &a.Signed, &nonce, &sender, &a.ChainID, &prepared, &preparedType, &claimType, &hashType, &signedType, &nonceType, &senderType, &chainType); err != nil {
			return nil, err
		}
		if preparedType != "text" || claimType != "text" || hashType != "text" || signedType != "blob" || nonceType != "integer" || senderType != "text" || chainType != "integer" {
			return nil, fmt.Errorf("invalid SQLite storage classes in signed attempt for claim %q", a.ClaimID)
		}
		if !validReconciliationClaimIdentity3386(a.ClaimID) || !common.IsHexAddress(sender) || !strings.HasPrefix(hash, "0x") || len(hash) != 66 || !isHexString(hash[2:]) || nonce < 0 || a.ChainID <= 0 || len(a.Signed) == 0 || len(a.Signed) > 128*1024 {
			return nil, fmt.Errorf("invalid durable signed attempt for claim %q", a.ClaimID)
		}
		a.Hash = common.HexToHash(hash)
		a.Sender = common.HexToAddress(sender)
		if a.Hash == (common.Hash{}) || a.Sender == (common.Address{}) {
			return nil, fmt.Errorf("invalid durable signed attempt for claim %q", a.ClaimID)
		}
		a.Nonce = uint64(nonce)
		a.PreparedAt, err = time.Parse(time.RFC3339Nano, prepared)
		if err != nil || a.PreparedAt.IsZero() {
			return nil, fmt.Errorf("invalid signed attempt preparation time for claim %q", a.ClaimID)
		}
		if err := validateStoredSignedAttempt(a); err != nil {
			return nil, fmt.Errorf("invalid durable signed attempt for claim %q: %w", a.ClaimID, err)
		}
		result = append(result, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	// Iter998: do not return a successful recovery snapshot if the caller
	// canceled after the final signed attempt was decoded.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("finish signed recovery snapshot: %w", err)
	}
	return result, nil
}

func isHexString(s string) bool {
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// validateStoredSignedAttempt prevents corrupted journal rows from reaching
// RPC inspection or being presented as trustworthy recovery evidence.
func validateStoredSignedAttempt(a UnresolvedSignedAttempt) error {
	// Iter1846: this validator is also called outside the full-journal scan.
	// Never let a direct lookup trust pre-EVM or zero preparation evidence.
	if a.PreparedAt.IsZero() || a.PreparedAt.Year() < 2000 {
		return fmt.Errorf("invalid signed attempt preparation chronology")
	}
	if len(a.Signed) == 0 || len(a.Signed) > 128*1024 {
		return fmt.Errorf("signed attempt envelope outside bounded recovery domain")
	}
	if !validReconciliationClaimIdentity3386(a.ClaimID) {
		return fmt.Errorf("invalid signed attempt claim identity")
	}
	var signedTx types.Transaction
	if err := signedTx.UnmarshalBinary(a.Signed); err != nil {
		return fmt.Errorf("decode signed bytes: %w", err)
	}
	if !signedTx.Protected() || signedTx.Hash() != a.Hash || signedTx.Nonce() != a.Nonce || signedTx.ChainId().Cmp(big.NewInt(a.ChainID)) != 0 {
		return fmt.Errorf("signed hash, nonce or protected chain ID mismatch")
	}
	recovered, err := types.Sender(types.LatestSignerForChainID(big.NewInt(a.ChainID)), &signedTx)
	if err != nil || recovered != a.Sender {
		return fmt.Errorf("signed sender mismatch or invalid signature: %v", err)
	}
	return nil
}
