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
	// Iter449: do not panic during startup diagnostics on an absent store.
	if s == nil || s.db == nil {
		return 0, fmt.Errorf("signed journal count requires sqlite store")
	}
	if ctx == nil {
		return 0, fmt.Errorf("signed journal count requires context")
	}
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL`).Scan(&count)
	return count, err
}

// SignedTransactionAttempt returns the durable signed bytes for an operator
// reconciliation process; it NEVER automatically resubmits them.
// SignedTransactionAttempt returns cryptographically checked, unresolved signed
// bytes. A valid-looking stored hash alone is not sufficient recovery evidence.
// The read is observational only: it never broadcasts or resolves the attempt.
func (s *Store) SignedTransactionAttempt(ctx context.Context, claimID string) (common.Hash, []byte, error) {
	if s == nil || s.db == nil || ctx == nil || claimID == "" {
		return common.Hash{}, nil, fmt.Errorf("signed attempt lookup requires store, context and claim ID")
	}
	var hashString, senderString string
	var payload []byte
	var nonce, chainID int64
	var hashType, payloadType, nonceType, senderType, chainType string
	err := s.db.QueryRowContext(ctx, `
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
	return a.Hash, append([]byte(nil), a.Signed...), nil
}
