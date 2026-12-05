package sqlite

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// releaseReconciliationFenceBounded6488_14 gives cleanup enough time to
// outlive SQLite's 5s busy_timeout without extending the lease itself.
// A release is attempted with the exact last published token; its generation,
// owner and expiry are still checked by ReleaseReconciliationFence in SQLite.
// A failed, expired, or contested release remains an error (fail closed).
func (s *Store) releaseReconciliationFenceBounded6488_14(token ReconciliationFence) error {
	now := time.Now()
	if !token.ExpiresAt.After(now) {
		return errors.New("reconciliation cleanup requires a live fence token")
	}
	// Bound a retrying cleanup independently of the canceled RPC context.
	// The 100ms margin prevents the cleanup budget from extending beyond the
	// published expiry even if a SQLite writer holds the database lock.
	deadline := now.Add(15 * time.Second)
	if authorityDeadline := token.ExpiresAt.Add(-100 * time.Millisecond); authorityDeadline.Before(deadline) {
		deadline = authorityDeadline
	}
	if !deadline.After(now) {
		return errors.New("reconciliation cleanup authority window exhausted")
	}
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()
	start := time.Now()
	// ReleaseReconciliationFence's shared retry policy stops after 25 BUSY
	// attempts (about 500ms for immediate BUSY). Cleanup must withstand
	// longer legitimate writer contention without loosening the lease checks.
	// Use one retry loop, not nested retry loops; all attempts run the same
	// fenced transaction and reject changed/expired authority immediately.
	if s == nil || s.db == nil || token.Generation <= 0 || !validFenceInput(token.Owner, time.Second) {
		return errors.New("invalid reconciliation cleanup store or fence token")
	}
	var err error
	for attempt := 0; attempt < 250; attempt++ {
		if err = ctx.Err(); err != nil {
			break
		}
		err = s.releaseReconciliationFenceOnce1855(ctx, token)
		if ctxErr := ctx.Err(); ctxErr != nil {
			err = ctxErr
			break
		}
		if err == nil || !isSQLiteBusyReservation(err) {
			break
		}
		// Check the remaining authority before another transaction is opened.
		// A failed cleanup cannot be "recovered" using a successor token.
		if !token.ExpiresAt.After(time.Now()) {
			err = errors.New("reconciliation cleanup lease expired during contention")
			break
		}
		backoff := time.NewTimer(60 * time.Millisecond)
		select {
		case <-ctx.Done():
			backoff.Stop()
			err = ctx.Err()
		case <-backoff.C:
		}
		if err != nil && !isSQLiteBusyReservation(err) {
			break
		}
	}
	if err != nil {
		// Duration is safe operational metadata: never include owner/token or
		// private claim details in the diagnostic.
		return fmt.Errorf("cleanup elapsed=%s: %w", time.Since(start).Truncate(time.Millisecond), err)
	}
	return nil
}
