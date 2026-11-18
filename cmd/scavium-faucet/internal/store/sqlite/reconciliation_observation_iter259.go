package sqlite

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// InspectAndRecordSendingObservation records a diagnostic RPC observation only
// while holding the exact live database fence. It NEVER changes a payout status,
// resolves a signed attempt, frees a nonce, or authorizes broadcasting.
// RPC is called outside a write transaction. The write transaction revalidates
// the fence and the exact signed journal bytes before recording the observation.
func (s *Store) InspectAndRecordSendingObservation(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64, token ReconciliationFence) (*SendingRPCInspection, error) {
	report, _, err := s.inspectAndRecordSendingObservationWithID(ctx, client, claimID, minConfirmations, token)
	return report, err
}

func (s *Store) inspectAndRecordSendingObservationWithID(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64, token ReconciliationFence) (*SendingRPCInspection, int64, error) {
	// Reject invalid operator input before opening SQLite or issuing RPC.
	if s == nil || s.db == nil || ctx == nil || nilChainClient328(client) || claimID == "" || minConfirmations == 0 || minConfirmations > math.MaxInt64 {
		return nil, 0, errors.New("invalid fenced observation input")
	}
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	if token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return nil, 0, errors.New("invalid reconciliation fence")
	}
	// Preflight ensures an expired or stale worker never initiates RPC.
	pre, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	if err = ValidateReconciliationFenceTx(ctx, pre, token); err != nil {
		_ = pre.Rollback()
		return nil, 0, fmt.Errorf("reconciliation fence preflight: %w", err)
	}
	if err = pre.Rollback(); err != nil {
		return nil, 0, err
	}
	before, err := s.LoadUnresolvedSendingPayout(ctx, claimID)
	if err != nil {
		return nil, 0, err
	}
	report, err := s.InspectUnresolvedSendingOnChain(ctx, client, claimID, minConfirmations)
	if err != nil {
		return nil, 0, err
	}
	snapshot, err := s.LoadUnresolvedSendingPayout(ctx, claimID)
	if err != nil {
		return nil, 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	// Take the SQLite write reservation before reading evidence. Never compare
	// RFC3339Nano timestamps as strings: optional fractional seconds break
	// lexicographical ordering. ValidateReconciliationFenceTx parses the time.
	// Otherwise a
	// deferred read transaction may race another writer before the INSERT.
	lock, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation WHERE id=1 AND generation=? AND owner=?`, token.Generation, token.Owner)
	if err != nil {
		return nil, 0, fmt.Errorf("reserve reconciliation writer: %w", err)
	}
	locked, err := lock.RowsAffected()
	if err != nil || locked != 1 {
		return nil, 0, errors.New("reconciliation writer lost its fence")
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return nil, 0, fmt.Errorf("reconciliation fence expired during RPC: %w", err)
	}
	if before.Identity != snapshot.Identity || before.ClaimID != snapshot.ClaimID || !before.PreparedAt.Equal(snapshot.PreparedAt) || !bytes.Equal(before.SignedTx, snapshot.SignedTx) {
		return nil, 0, errors.New("signed journal changed during RPC observation")
	}
	// Recheck journal and request state under the SAME write transaction as the
	// observation INSERT, preventing a state mutation between validation and write.
	var status, hash, sender, prepared, updated string
	var nonce, chainID int64
	var raw []byte
	var resolvedType, claimType, statusType, hashType, senderType, nonceType, chainType, rawType, preparedType, updatedType string
	err = tx.QueryRowContext(ctx, `SELECT r.status,a.tx_hash,a.sender_address,a.nonce,a.chain_id,a.signed_tx,typeof(a.resolved_at),a.prepared_at,r.updated_at,
		typeof(r.id),typeof(r.status),typeof(a.tx_hash),typeof(a.sender_address),typeof(a.nonce),typeof(a.chain_id),typeof(a.signed_tx),typeof(a.prepared_at),typeof(r.updated_at)
		FROM requests r JOIN signed_transaction_attempts a ON a.claim_id=r.id WHERE r.id=?`, claimID).Scan(&status, &hash, &sender, &nonce, &chainID, &raw, &resolvedType, &prepared, &updated,
		&claimType, &statusType, &hashType, &senderType, &nonceType, &chainType, &rawType, &preparedType, &updatedType)
	if err != nil {
		return nil, 0, fmt.Errorf("recheck journal inside fence: %w", err)
	}
	// SQLite drivers may coerce BLOB values into Go strings. Verify the physical
	// storage class before trusting evidence for a durable RPC observation.
	if claimType != "text" || statusType != "text" || hashType != "text" || senderType != "text" || nonceType != "integer" || chainType != "integer" || rawType != "blob" || preparedType != "text" || updatedType != "text" {
		return nil, 0, errors.New("corrupt sending journal SQLite storage types during fenced observation")
	}
	if status != "sending" || resolvedType != "null" || hash != snapshot.Identity.TxHash || sender != snapshot.Identity.SenderAddress || nonce != snapshot.Identity.Nonce || chainID != snapshot.Identity.ChainID || !bytes.Equal(raw, snapshot.SignedTx) {
		return nil, 0, errors.New("journal changed before fenced observation")
	}
	preparedAt, err := time.Parse(time.RFC3339Nano, prepared)
	if err != nil || !preparedAt.Equal(snapshot.PreparedAt) {
		return nil, 0, errors.New("prepared timestamp changed before fenced observation")
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updated)
	if err != nil || !updatedAt.Equal(report.Evidence.UpdatedAt) {
		return nil, 0, errors.New("claim updated during fenced observation")
	}
	// Ensure a second signed attempt or sending claim has not appeared.
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&count); err != nil || count != 1 {
		return nil, 0, errors.New("ambiguous signed attempt during fenced observation")
	}
	// A batch may contain several independent sending requests. Only the
	// identity being inspected must remain unique and in sending state.
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id=? AND status='sending'`, claimID).Scan(&count); err != nil || count != 1 {
		return nil, 0, errors.New("ambiguous sending claim during fenced observation")
	}
	// Validate again immediately before persistence, including a lease that
	// might have expired while reading the journal inside this transaction.
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return nil, 0, fmt.Errorf("reconciliation fence expired before insert: %w", err)
	}
	boolInt := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,?,?,?,?)`, claimID, hash, token.Generation, token.Owner, boolInt(report.Chain.ReceiptFound), boolInt(report.Chain.Confirmed), boolInt(report.Chain.Reverted), time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return nil, 0, fmt.Errorf("persist diagnostic observation: %w", err)
	}
	observationID, err := result.LastInsertId()
	if err != nil || observationID <= 0 {
		return nil, 0, errors.New("missing inserted reconciliation observation identity")
	}
	// Iter997: cancellation after observation INSERT must roll back the
	// diagnostic row rather than intentionally committing stale evidence.
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	return report, observationID, nil
}
