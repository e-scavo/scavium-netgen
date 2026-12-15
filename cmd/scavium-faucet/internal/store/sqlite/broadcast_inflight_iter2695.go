package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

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
	// Iter2925: a signed RPC submission must not overlap an active
	// reconciliation lease, even if the process-level RPC lock is free.
	if err = rejectActiveReconciliationFence2925(ctx, tx); err != nil {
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
	// Iter2919: an AFTER INSERT trigger can remove or mutate the marker
	// while SQLite still reports a successful insert. Do not start an
	// external RPC without its exact durable recovery barrier.
	var storedClaim, storedHash, markerKind, claimKind, hashKind string
	// Iter2920: a trigger can relocate the marker away from the sentinel id=1.
	// Check both the sentinel and its SQLite storage class before any RPC.
	if err := tx.QueryRowContext(ctx, `SELECT claim_id,tx_hash,typeof(id),typeof(claim_id),typeof(tx_hash) FROM broadcast_inflight WHERE id=1`).Scan(&storedClaim, &storedHash, &markerKind, &claimKind, &hashKind); err != nil {
		return fmt.Errorf("inspect RPC marker after insertion: %w", err)
	}
	if storedClaim != claimID || storedHash != hash.Hex() || markerKind != "integer" || claimKind != "text" || hashKind != "text" {
		return errors.New("RPC marker changed during insertion")
	}
	// Iter2923: AFTER INSERT triggers can mutate the signed journal after
	// the initial authorization. Recheck the complete signed payload, nonce,
	// signer, chain and unresolved request in the same writer transaction.
	if err := authorizeSignedBroadcastTx2723(ctx, tx, claimID, hash); err != nil {
		return fmt.Errorf("signed RPC journal changed during marker insertion: %w", err)
	}
	// Iter2926: an INSERT trigger may acquire a reconciliation lease
	// after the first fence check. Reject the overlapping authorities.
	if err = rejectActiveReconciliationFence2925(ctx, tx); err != nil {
		return err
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
	// Iter2927: an active reconciliation lease cannot coexist with the live
	// RPC window. Fail closed before releasing the durable marker.
	if err := rejectActiveReconciliationFence2925(ctx, tx); err != nil {
		return fmt.Errorf("reconciliation lease active during RPC release: %w", err)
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
	// Iter2917: RowsAffected reports the DELETE even when an AFTER DELETE
	// trigger recreates the marker. Never release the OS lock or commit a
	// supposedly closed RPC window while a durable barrier still exists.
	var remaining int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&remaining); err != nil {
		return fmt.Errorf("inspect RPC marker after deletion: %w", err)
	}
	if remaining != 0 {
		return errors.New("RPC window marker reappeared during release")
	}
	// Iter2922: an AFTER DELETE trigger can change the signed journal or
	// request status after the earlier ownership check. Do not commit the
	// marker removal when the journal no longer authorizes a clean close.
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts a JOIN requests r ON r.id=a.claim_id WHERE a.claim_id=? AND a.tx_hash=? AND a.resolved_at IS NULL AND r.status='sending'`, claimID, hash.Hex()).Scan(&pending); err != nil {
		return fmt.Errorf("revalidate signed RPC journal after deletion: %w", err)
	}
	if pending != 1 {
		return errors.New("signed RPC journal ownership changed during release")
	}
	// Iter2924: a DELETE trigger can preserve the unresolved row while
	// corrupting nonce, signer, chain or signed bytes. Count alone is not
	// sufficient to release the recovery barrier.
	if err := validateSignedBroadcastJournalTx6572(ctx, tx, claimID, hash); err != nil {
		return fmt.Errorf("signed RPC journal changed during marker release: %w", err)
	}
	// Iter2928: a DELETE trigger may create a lease after the initial
	// check. Roll back the marker removal and the lease mutation together.
	if err := rejectActiveReconciliationFence2925(ctx, tx); err != nil {
		return fmt.Errorf("reconciliation lease appeared during RPC release: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	unlockBroadcastFile(s.broadcastLock)
	s.broadcastLock = nil
	return nil
}

// rejectActiveReconciliationFence2925 validates the durable lease in the
// same SQLite writer transaction as RPC authorization. An expired lease is
// not active, but malformed authority is never silently treated as expired.
func rejectActiveReconciliationFence2925(ctx context.Context, tx *sql.Tx) error {
	var generation int64
	var owner, expiry, gt, ot, et string
	if err := tx.QueryRowContext(ctx, `SELECT generation,owner,expires_at,typeof(generation),typeof(owner),typeof(expires_at) FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner, &expiry, &gt, &ot, &et); err != nil {
		return fmt.Errorf("inspect reconciliation lease before RPC: %w", err)
	}
	parsed, err := parseStoredFenceExpiry916(expiry)
	if err != nil || generation < 0 || gt != "integer" || ot != "text" || et != "text" || !validUnownedFence918(owner, expiry) || (owner != "" && (generation == 0 || !validFenceInput(owner, time.Second))) {
		return errors.New("invalid reconciliation lease during RPC authorization")
	}
	if owner != "" && parsed.After(time.Now().UTC()) {
		return errors.New("RPC submission blocked by active reconciliation lease")
	}
	return nil
}
