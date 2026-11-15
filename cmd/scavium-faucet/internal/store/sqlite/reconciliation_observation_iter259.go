package sqlite

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
)

// InspectAndRecordSendingObservation records a diagnostic RPC observation only
// while holding the exact live database fence. It NEVER changes a payout status,
// resolves a signed attempt, frees a nonce, or authorizes broadcasting.
// RPC is called outside a write transaction. The write transaction revalidates
// the fence and the exact signed journal bytes before recording the observation.
func (s *Store) InspectAndRecordSendingObservation(ctx context.Context, client chain.ChainClient, claimID string, minConfirmations uint64, token ReconciliationFence) (*SendingRPCInspection, error) {
	if token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return nil, errors.New("invalid reconciliation fence")
	}
	// Preflight ensures an expired or stale worker never initiates RPC.
	pre, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if err = ValidateReconciliationFenceTx(ctx, pre, token); err != nil {
		_ = pre.Rollback()
		return nil, fmt.Errorf("reconciliation fence preflight: %w", err)
	}
	if err = pre.Rollback(); err != nil {
		return nil, err
	}
	before, err := s.LoadUnresolvedSendingPayout(ctx, claimID)
	if err != nil {
		return nil, err
	}
	report, err := s.InspectUnresolvedSendingOnChain(ctx, client, claimID, minConfirmations)
	if err != nil {
		return nil, err
	}
	snapshot, err := s.LoadUnresolvedSendingPayout(ctx, claimID)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	// Take the SQLite write reservation before reading evidence. Otherwise a
	// deferred read transaction may race another writer before the INSERT.
	lock, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation WHERE id=1 AND generation=? AND owner=? AND expires_at>?`, token.Generation, token.Owner, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return nil, fmt.Errorf("reserve reconciliation writer: %w", err)
	}
	locked, err := lock.RowsAffected()
	if err != nil || locked != 1 {
		return nil, errors.New("reconciliation writer lost its fence")
	}
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return nil, fmt.Errorf("reconciliation fence expired during RPC: %w", err)
	}
	if before.Identity != snapshot.Identity || before.ClaimID != snapshot.ClaimID || !before.PreparedAt.Equal(snapshot.PreparedAt) || !bytes.Equal(before.SignedTx, snapshot.SignedTx) {
		return nil, errors.New("signed journal changed during RPC observation")
	}
	// Recheck journal and request state under the SAME write transaction as the
	// observation INSERT, preventing a state mutation between validation and write.
	var status, hash, sender, prepared, updated string
	var nonce, chainID int64
	var raw []byte
	var resolvedType string
	err = tx.QueryRowContext(ctx, `SELECT r.status,a.tx_hash,a.sender_address,a.nonce,a.chain_id,a.signed_tx,typeof(a.resolved_at),a.prepared_at,r.updated_at FROM requests r JOIN signed_transaction_attempts a ON a.claim_id=r.id WHERE r.id=?`, claimID).Scan(&status, &hash, &sender, &nonce, &chainID, &raw, &resolvedType, &prepared, &updated)
	if err != nil {
		return nil, fmt.Errorf("recheck journal inside fence: %w", err)
	}
	if status != "sending" || resolvedType != "null" || hash != snapshot.Identity.TxHash || sender != snapshot.Identity.SenderAddress || nonce != snapshot.Identity.Nonce || chainID != snapshot.Identity.ChainID || !bytes.Equal(raw, snapshot.SignedTx) {
		return nil, errors.New("journal changed before fenced observation")
	}
	preparedAt, err := time.Parse(time.RFC3339Nano, prepared)
	if err != nil || !preparedAt.Equal(snapshot.PreparedAt) {
		return nil, errors.New("prepared timestamp changed before fenced observation")
	}
	updatedAt, err := time.Parse(time.RFC3339Nano, updated)
	if err != nil || !updatedAt.Equal(report.Evidence.UpdatedAt) {
		return nil, errors.New("claim updated during fenced observation")
	}
	// Ensure a second signed attempt or sending claim has not appeared.
	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&count); err != nil || count != 1 {
		return nil, errors.New("ambiguous signed attempt during fenced observation")
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&count); err != nil || count != 1 {
		return nil, errors.New("ambiguous sending inventory during fenced observation")
	}
	// Validate again immediately before persistence, including a lease that
	// might have expired while reading the journal inside this transaction.
	if err := ValidateReconciliationFenceTx(ctx, tx, token); err != nil {
		return nil, fmt.Errorf("reconciliation fence expired before insert: %w", err)
	}
	boolInt := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,?,?,?,?)`, claimID, hash, token.Generation, token.Owner, boolInt(report.Chain.ReceiptFound), boolInt(report.Chain.Confirmed), boolInt(report.Chain.Reverted), time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		return nil, fmt.Errorf("persist diagnostic observation: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return report, nil
}
