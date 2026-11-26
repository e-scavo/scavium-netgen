package sqlite

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

// BeginSignedBroadcast is the durable linearization point for network
// submission. Reconciliation fence acquisition must check the same SQLite
// writer epoch. A crash deliberately preserves the marker for manual review.
func (s *Store) BeginSignedBroadcast(ctx context.Context, claimID string, hash common.Hash) error {
	if s == nil || s.db == nil || ctx == nil || claimID == "" || strings.TrimSpace(claimID) != claimID || hash == (common.Hash{}) {
		return errors.New("invalid durable RPC window identity")
	}
	s.broadcastLockMu.Lock()
	defer s.broadcastLockMu.Unlock()
	if s.broadcastLock != nil {
		return errors.New("RPC process lock already held")
	}
	lock, lockErr := s.broadcastLockFile(ctx)
	if lockErr != nil {
		return lockErr
	}
	retained := false
	defer func() {
		if !retained {
			unlockBroadcastFile(lock)
		}
	}()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=generation WHERE id=1`); err != nil {
		return err
	}
	// Iter2723: revalidate the signed bytes, nonce, signer and journal identity
	// under the SAME writer transaction that inserts the durable RPC marker.
	if err = authorizeSignedBroadcastTx2723(ctx, tx, claimID, hash); err != nil {
		return err
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id WHERE a.claim_id=? AND a.tx_hash=? AND a.resolved_at IS NULL AND r.status='sending'`, claimID, hash.Hex()).Scan(&count); err != nil {
		return err
	}
	if count != 1 {
		return errors.New("signed RPC window lost journal ownership")
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,?,?)`, claimID, hash.Hex()); err != nil {
		return fmt.Errorf("RPC window already active or unavailable: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.broadcastLock = lock
	retained = true
	return nil
}

// EndSignedBroadcast releases only the exact marker, after the RPC returns.
// The journal itself remains unresolved until durable ACK/reconciliation.
func (s *Store) EndSignedBroadcast(ctx context.Context, claimID string, hash common.Hash) error {
	if s == nil || s.db == nil || ctx == nil || claimID == "" || hash == (common.Hash{}) {
		return errors.New("invalid RPC window release")
	}
	// Only the Store which acquired the OS process lock may end the RPC
	// window. Another SQLite connection must not clear the marker while
	// the original SendTransaction is still executing. Hold the mutex until
	// the durable delete commits and the OS lock is released.
	s.broadcastLockMu.Lock()
	defer s.broadcastLockMu.Unlock()
	if s.broadcastLock == nil {
		return errors.New("RPC window release requires local process-lock ownership")
	}
	// Iter2727: never erase the durable marker when the lock pathname was
	// replaced while the network RPC was active. Keep the marker and the
	// original descriptor so recovery cannot mistake this for a clean end.
	if err := validateBroadcastLockIdentity2726(s.broadcastLock); err != nil {
		return fmt.Errorf("RPC lock identity lost during broadcast: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Iter2728: SQLite comparison affinity can equate different storage classes.
	// Never remove an altered durable RPC marker on a coerced match: preserve
	// the barrier for explicit recovery and review instead.
	var markerID, markerClaim, markerHash string
	var actualClaim, actualHash string
	if err := tx.QueryRowContext(ctx, `SELECT typeof(id),typeof(claim_id),typeof(tx_hash),claim_id,tx_hash FROM broadcast_inflight WHERE id=1`).Scan(&markerID, &markerClaim, &markerHash, &actualClaim, &actualHash); err != nil {
		return fmt.Errorf("inspect durable RPC marker before release: %w", err)
	}
	if markerID != "integer" || markerClaim != "text" || markerHash != "text" || actualClaim != claimID || actualHash != hash.Hex() {
		return errors.New("durable RPC marker identity or storage class changed")
	}
	// Iter2730: ending the external RPC window must not erase the only
	// recovery barrier if the signed attempt was concurrently resolved or
	// its request moved out of sending. Such a transition contradicts the
	// live RPC exclusion protocol and requires explicit investigation.
	var pending int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id WHERE a.claim_id=? AND a.tx_hash=? AND a.resolved_at IS NULL AND r.status='sending'`, claimID, hash.Hex()).Scan(&pending); err != nil {
		return fmt.Errorf("revalidate signed RPC journal before release: %w", err)
	}
	if pending != 1 {
		return errors.New("signed RPC journal ownership changed before release")
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM broadcast_inflight WHERE id=1 AND claim_id=? AND tx_hash=?`, claimID, hash.Hex())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return errors.New("RPC window marker missing or changed")
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	return nil
}
