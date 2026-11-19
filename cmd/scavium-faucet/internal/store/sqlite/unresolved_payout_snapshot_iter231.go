package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// UnresolvedPayoutSnapshot is a read-only copy of a durable signed transaction.
// Its SignedTx must NEVER be broadcast by a recovery process. Only pass it to
// chain.InspectPersistedPayout to verify identity and obtain RPC evidence.
type UnresolvedPayoutSnapshot struct {
	ClaimID    string
	Identity   chain.PersistedPayoutIdentity
	SignedTx   []byte
	PreparedAt time.Time
}

// LoadUnresolvedSendingPayout returns a single unresolved signed transaction
// from an active sending claim in one consistent SQLite read snapshot. Missing,
// ambiguous, or malformed evidence fails closed. No payout state is modified.
func (s *Store) LoadUnresolvedSendingPayout(ctx context.Context, claimID string) (*UnresolvedPayoutSnapshot, error) {
	// Iter1047: malformed recovery readers must fail closed before opening SQLite.
	if s == nil || s.db == nil {
		return nil, errors.New("unresolved payout snapshot requires sqlite store")
	}
	if ctx == nil {
		return nil, errors.New("recovery evidence requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if claimID == "" || strings.TrimSpace(claimID) != claimID {
		return nil, errors.New("invalid reconciliation claim ID")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("begin payout evidence snapshot: %w", err)
	}
	defer tx.Rollback()
	var sendingCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sendingCount); err != nil {
		return nil, fmt.Errorf("count sending reservations: %w", err)
	}
	if sendingCount != 1 {
		return nil, fmt.Errorf("expected exactly one sending reservation, got %d", sendingCount)
	}
	var status, idType, statusType, createdType, updatedType, created, updated string
	err = tx.QueryRowContext(ctx, `SELECT status,typeof(id),typeof(status),typeof(created_at),typeof(updated_at),created_at,updated_at FROM requests WHERE id=?`, claimID).Scan(&status, &idType, &statusType, &createdType, &updatedType, &created, &updated)
	if err != nil {
		return nil, fmt.Errorf("lookup sending claim: %w", err)
	}
	if status != "sending" || idType != "text" || statusType != "text" || createdType != "text" || updatedType != "text" {
		return nil, errors.New("claim is not a canonical sending reservation")
	}
	createdAt, err := time.Parse(time.RFC3339Nano, created)
	if err != nil {
		return nil, fmt.Errorf("invalid sending claim creation time: %w", err)
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updated)
	if err != nil || updatedAt.Before(createdAt) {
		return nil, errors.New("invalid sending claim chronology")
	}
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&n); err != nil {
		return nil, fmt.Errorf("count signed attempts: %w", err)
	}
	if n != 1 {
		return nil, fmt.Errorf("expected exactly one signed attempt for claim, got %d", n)
	}
	var out UnresolvedPayoutSnapshot
	var prepared, hashType, senderType, claimType, payloadType, preparedType, resolvedType, nonceType, chainType string
	out.ClaimID = claimID
	err = tx.QueryRowContext(ctx, `SELECT tx_hash,sender_address,nonce,chain_id,signed_tx,prepared_at,typeof(tx_hash),typeof(sender_address),typeof(claim_id),typeof(signed_tx),typeof(prepared_at),typeof(resolved_at),typeof(nonce),typeof(chain_id)
 FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claimID).Scan(&out.Identity.TxHash, &out.Identity.SenderAddress, &out.Identity.Nonce, &out.Identity.ChainID, &out.SignedTx, &prepared, &hashType, &senderType, &claimType, &payloadType, &preparedType, &resolvedType, &nonceType, &chainType)
	if err != nil {
		return nil, fmt.Errorf("read unresolved signed attempt: %w", err)
	}
	if hashType != "text" || senderType != "text" || claimType != "text" || payloadType != "blob" || preparedType != "text" || resolvedType != "null" || nonceType != "integer" || chainType != "integer" || len(out.SignedTx) == 0 || len(out.SignedTx) > 128*1024 || out.Identity.ChainID <= 0 || out.Identity.Nonce < 0 {
		return nil, errors.New("invalid signed attempt physical types or metadata")
	}
	out.PreparedAt, err = time.Parse(time.RFC3339Nano, prepared)
	if err != nil {
		return nil, fmt.Errorf("invalid signed attempt preparation time: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("finish payout evidence snapshot: %w", err)
	}
	return &out, nil
}
