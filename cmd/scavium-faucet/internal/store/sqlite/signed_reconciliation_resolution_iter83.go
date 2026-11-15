package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/big"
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
	if claimID == "" || !evidence.ReceiptFound || !evidence.Confirmed || evidence.Reverted || evidence.Hash == (common.Hash{}) || evidence.Confirmations == 0 || evidence.BlockNumber > math.MaxInt64 || evidence.GasUsed > math.MaxInt64 {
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
	if !common.IsHexAddress(senderString) || common.HexToHash(hashString) != evidence.Hash || nonce < 0 || chainID <= 0 {
		return fmt.Errorf("journal evidence mismatch")
	}
	var signedTx types.Transaction
	if err := signedTx.UnmarshalBinary(signed); err != nil {
		return fmt.Errorf("decode journal transaction: %w", err)
	}
	if signedTx.Hash() != evidence.Hash || signedTx.Nonce() != uint64(nonce) || !signedTx.Protected() || signedTx.ChainId().Cmp(big.NewInt(chainID)) != 0 {
		return fmt.Errorf("journal transaction integrity mismatch")
	}
	recovered, err := types.Sender(types.LatestSignerForChainID(signedTx.ChainId()), &signedTx)
	if err != nil || recovered != common.HexToAddress(senderString) {
		return fmt.Errorf("journal signer integrity mismatch: %v", err)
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
