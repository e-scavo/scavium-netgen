package sqlite

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// validateExclusiveRecoverySnapshot336 checks that the entire unresolved signed
// journal matches the sole active sending reservation. It never changes state.
// Callers must still revalidate the fence in each state-changing transaction.
func (s *Store) validateExclusiveRecoverySnapshot336(ctx context.Context, attempts []UnresolvedSignedAttempt) error {
	// Iter1047: malformed recovery readers must fail closed before opening SQLite.
	if s == nil || s.db == nil {
		return errors.New("exclusive recovery snapshot requires sqlite store")
	}
	if ctx == nil {
		return errors.New("recovery snapshot requires context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := inspectExclusiveSendingInventory(ctx, tx); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, typeof(id) FROM requests WHERE status='sending' LIMIT 2`)
	if err != nil {
		return err
	}
	var sending []string
	for rows.Next() {
		var id, storageClass string
		if err := rows.Scan(&id, &storageClass); err != nil {
			rows.Close()
			return err
		}
		if storageClass != "text" {
			rows.Close()
			return errors.New("non-text sending claim identity")
		}
		sending = append(sending, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if len(sending) != len(attempts) {
		return fmt.Errorf("sending/journal cardinality mismatch: %d/%d", len(sending), len(attempts))
	}
	if len(sending) == 1 && attempts[0].ClaimID != sending[0] {
		return errors.New("sending/journal claim mismatch")
	}
	// Iter5228: also count the entire unresolved journal in this same
	// transaction. Per-claim lookups alone cannot detect an orphan row when
	// the expected snapshot is empty or the exclusive index is damaged.
	var unresolved int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&unresolved); err != nil {
		return fmt.Errorf("count unresolved signed journal: %w", err)
	}
	if unresolved != len(attempts) {
		return fmt.Errorf("unresolved journal cardinality mismatch: %d/%d", unresolved, len(attempts))
	}
	// Check the journal against the snapshot, not just the claim count.
	for _, attempt := range attempts {
		// Iter340: a snapshot comparison must not rely on SQLite's implicit
		// BLOB/TEXT or REAL/INTEGER conversions. Also reject ambiguous journals.
		rows, err := tx.QueryContext(ctx, `SELECT tx_hash,signed_tx,nonce,chain_id,sender_address,prepared_at,
            typeof(claim_id),typeof(tx_hash),typeof(signed_tx),typeof(nonce),typeof(chain_id),
            typeof(sender_address),typeof(prepared_at),typeof(resolved_at)
            FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, attempt.ClaimID)
		if err != nil {
			return fmt.Errorf("recheck signed journal %q: %w", attempt.ClaimID, err)
		}
		count := 0
		for rows.Next() {
			count++
			if count > 1 {
				rows.Close()
				return fmt.Errorf("ambiguous signed journal for claim %q", attempt.ClaimID)
			}
			var hash, sender, prepared string
			var signed []byte
			var nonce, chainID int64
			var claimType, hashType, signedType, nonceType, chainType, senderType, preparedType, resolvedType string
			if err := rows.Scan(&hash, &signed, &nonce, &chainID, &sender, &prepared, &claimType, &hashType, &signedType, &nonceType, &chainType, &senderType, &preparedType, &resolvedType); err != nil {
				rows.Close()
				return fmt.Errorf("scan signed journal %q: %w", attempt.ClaimID, err)
			}
			if claimType != "text" || hashType != "text" || signedType != "blob" || nonceType != "integer" || chainType != "integer" || senderType != "text" || preparedType != "text" || resolvedType != "null" {
				rows.Close()
				return fmt.Errorf("invalid signed journal storage classes for claim %q", attempt.ClaimID)
			}
			preparedAt, err := time.Parse(time.RFC3339Nano, prepared)
			if err != nil {
				rows.Close()
				return fmt.Errorf("invalid signed journal preparation time for claim %q: %w", attempt.ClaimID, err)
			}
			if attempt.PreparedAt.IsZero() || preparedAt.IsZero() || !preparedAt.Equal(attempt.PreparedAt) || hash != attempt.Hash.Hex() || string(signed) != string(attempt.Signed) || nonce < 0 || uint64(nonce) != attempt.Nonce || chainID != attempt.ChainID || sender != attempt.Sender.Hex() {
				rows.Close()
				return fmt.Errorf("signed journal changed for claim %q", attempt.ClaimID)
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return fmt.Errorf("iterate signed journal %q: %w", attempt.ClaimID, err)
		}
		if count != 1 {
			return fmt.Errorf("missing signed journal for claim %q", attempt.ClaimID)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
