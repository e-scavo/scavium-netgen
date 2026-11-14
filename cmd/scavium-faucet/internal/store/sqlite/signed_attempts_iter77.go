package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// ErrUnresolvedSignedTransaction means a previously prepared transfer might
// have been submitted. Operator reconciliation is mandatory before proceeding.
var ErrUnresolvedSignedTransaction = errors.New("unresolved signed transaction requires reconciliation")

// PrepareSignedTransaction durably commits the exact signed bytes before the
// RPC broadcast. It refuses to prepare a second attempt while ANY previous
// attempt remains unresolved, including attempts from a prior process.
func (s *Store) PrepareSignedTransaction(ctx context.Context, claimID string, hash common.Hash, signed []byte, nonce uint64, sender common.Address, chainID int64) error {
	if claimID == "" || hash == (common.Hash{}) || len(signed) == 0 || sender == (common.Address{}) || chainID <= 0 || nonce > uint64(^uint64(0)>>1) {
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
	var existingID string
	err = tx.QueryRowContext(ctx, `SELECT claim_id FROM signed_transaction_attempts WHERE resolved_at IS NULL LIMIT 1`).Scan(&existingID)
	if err == nil {
		return fmt.Errorf("%w: claim %s", ErrUnresolvedSignedTransaction, existingID)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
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
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&count)
	return count, err
}

// SignedTransactionAttempt returns the durable signed bytes for an operator
// reconciliation process; it NEVER automatically resubmits them.
func (s *Store) SignedTransactionAttempt(ctx context.Context, claimID string) (common.Hash, []byte, error) {
	var hashString string
	var payload []byte
	err := s.db.QueryRowContext(ctx, `SELECT tx_hash, signed_tx FROM signed_transaction_attempts WHERE claim_id = ? AND resolved_at IS NULL`, claimID).Scan(&hashString, &payload)
	if err != nil {
		return common.Hash{}, nil, err
	}
	if !strings.HasPrefix(hashString, "0x") || len(hashString) != 66 || !isHexString(hashString[2:]) {
		return common.Hash{}, nil, fmt.Errorf("invalid stored signed attempt hash")
	}
	hash := common.HexToHash(hashString)
	if hash == (common.Hash{}) || len(payload) == 0 || bytes.Equal(payload, []byte{}) {
		return common.Hash{}, nil, fmt.Errorf("invalid stored signed attempt")
	}
	return hash, payload, nil
}
