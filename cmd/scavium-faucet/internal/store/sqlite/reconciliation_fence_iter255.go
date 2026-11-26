package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ReconciliationFence is a database-scoped, monotonically increasing token.
// It does NOT authorize payout state changes, broadcasting or releasing claims.
// Callers must check its generation and expiry in the SAME write transaction
// as any eventual state transition; a check performed earlier is insufficient.
type ReconciliationFence struct {
	Generation int64
	Owner      string
	ExpiresAt  time.Time
}

func validFenceInput(owner string, ttl time.Duration) bool {
	if owner == "" || !utf8.ValidString(owner) || strings.TrimSpace(owner) != owner || len(owner) > 256 || ttl <= 0 || ttl > time.Hour {
		return false
	}
	// Iter789: control characters (including NUL/newlines) are not safe
	// identities for an operational lease, even when surrounded by text.
	for _, r := range owner {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

// parseStoredFenceExpiry916 rejects noncanonical SQLite timestamps. All writes
// from this store use UTC RFC3339Nano; accepting alternate encodings would
// conceal out-of-band edits to the authority record. The exact representation
// is checked before any acquisition, renewal, release or guarded mutation.
func parseStoredFenceExpiry916(raw string) (time.Time, error) {
	expiry, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid reconciliation fence expiry: %w", err)
	}
	if expiry.Location() != time.UTC || expiry.Format(time.RFC3339Nano) != raw {
		return time.Time{}, errors.New("noncanonical reconciliation fence expiry")
	}
	return expiry, nil
}

// validUnownedFence918 enforces the only unowned state written by migration
// 014 and ReleaseReconciliationFence. A different expired timestamp is not a
// release: it is durable authority corruption and must fail closed.
func validUnownedFence918(owner, expiry string) bool {
	// Iter2165: the epoch sentinel is reserved exclusively for the unowned
	// state. A nonempty owner paired with this sentinel is not an ordinary
	// expired lease: it is an impossible partial release / corrupt authority
	// record and must not be silently replaced by a new generation.
	if owner != "" {
		return expiry != "1970-01-01T00:00:00Z"
	}
	return expiry == "1970-01-01T00:00:00Z"
}

// verifyFenceWrite2244 checks the actual row after UPDATE, including any
// effects of SQLite triggers, in the same transaction. RowsAffected alone
// only describes the outer statement and cannot prove durable authority.
func verifyFenceWrite2244(ctx context.Context, tx *sql.Tx, generation int64, owner, expiry string) error {
	var g int64
	var o, e, gt, ot, et string
	if err := tx.QueryRowContext(ctx, `SELECT generation,owner,expires_at,typeof(generation),typeof(owner),typeof(expires_at) FROM reconciliation_fence WHERE id=1`).Scan(&g, &o, &e, &gt, &ot, &et); err != nil {
		return fmt.Errorf("verify reconciliation fence write: %w", err)
	}
	if g != generation || o != owner || e != expiry || gt != "integer" || ot != "text" || et != "text" {
		return errors.New("reconciliation fence write postcondition mismatch")
	}
	return nil
}

// AcquireReconciliationFence atomically obtains or replaces an expired lease.
// A live lease, even one owned by the same caller, cannot be acquired again:
// use RenewReconciliationFence with the exact token instead.
func (s *Store) AcquireReconciliationFence(ctx context.Context, owner string, ttl time.Duration) (*ReconciliationFence, error) {
	if s == nil || s.db == nil || ctx == nil {
		return nil, errors.New("reconciliation fence acquisition requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validFenceInput(owner, ttl) {
		return nil, errors.New("invalid reconciliation fence owner or TTL")
	}
	// Iter1851: an unrelated SQLite writer may temporarily hold the database.
	// Retry only BUSY failures, with the same bounded policy used by heartbeat
	// renewal. Each attempt starts a fresh transaction and rereads the epoch;
	// a competing owner is never overwritten or retried as BUSY.
	var acquired *ReconciliationFence
	err := retryBusyFenceOperation791(ctx, func() error {
		var attemptErr error
		acquired, attemptErr = s.acquireReconciliationFenceOnce1851(ctx, owner, ttl)
		return attemptErr
	})
	if err != nil {
		return nil, err
	}
	return acquired, nil
}

func (s *Store) acquireReconciliationFenceOnce1851(ctx context.Context, owner string, ttl time.Duration) (*ReconciliationFence, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var generation int64
	var existingOwner, existingExpiry string
	var generationType, ownerType, expiryType string
	err = tx.QueryRowContext(ctx, `SELECT generation,owner,expires_at,typeof(generation),typeof(owner),typeof(expires_at) FROM reconciliation_fence WHERE id=1`).Scan(&generation, &existingOwner, &existingExpiry, &generationType, &ownerType, &expiryType)
	if err != nil {
		return nil, fmt.Errorf("read reconciliation fence: %w", err)
	}
	// Iter1847: measure the lease boundary after reading the persisted owner.
	// Beginning a transaction can wait behind another SQLite writer; a clock
	// captured before that wait could reject an already-expired predecessor.
	now := time.Now().UTC()
	expires := now.Add(ttl)
	oldExpiry, err := parseStoredFenceExpiry916(existingExpiry)
	if err != nil || generation < 0 || generationType != "integer" || ownerType != "text" || expiryType != "text" || (existingOwner != "" && (generation == 0 || !validFenceInput(existingOwner, time.Second))) || (!validUnownedFence918(existingOwner, existingExpiry)) {
		return nil, errors.New("corrupt reconciliation fence")
	}
	// Iter2695: the RPC barrier is durable and is not a timed lease. A
	// crashed sender may have submitted its signed transaction; operator
	// recovery must explicitly resolve this ambiguity before reconciliation
	// can take exclusive ownership.
	var inflight int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&inflight); err != nil {
		return nil, fmt.Errorf("inspect RPC in-flight barrier: %w", err)
	}
	if inflight != 0 {
		return nil, errors.New("reconciliation blocked by durable RPC in-flight barrier")
	}
	if existingOwner != "" && oldExpiry.After(now) {
		return nil, errors.New("reconciliation fence already held")
	}
	if generation == int64(^uint64(0)>>1) {
		return nil, errors.New("reconciliation fence generation exhausted")
	}
	result, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET generation=?,owner=?,expires_at=? WHERE id=1 AND generation=? AND owner=? AND expires_at=?`, generation+1, owner, expires.Format(time.RFC3339Nano), generation, existingOwner, existingExpiry)
	if err != nil {
		return nil, err
	}
	rows, err := result.RowsAffected()
	if err != nil || rows != 1 {
		return nil, errors.New("reconciliation fence concurrently changed")
	}
	if err := verifyFenceWrite2244(ctx, tx, generation+1, owner, expires.Format(time.RFC3339Nano)); err != nil {
		return nil, err
	}
	// Iter2911: an AFTER UPDATE trigger may create a durable RPC barrier
	// after the initial inventory read. The lease and barrier must never
	// commit together: recheck inside this same write transaction.
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&inflight); err != nil {
		return nil, fmt.Errorf("recheck RPC in-flight barrier: %w", err)
	}
	if inflight != 0 {
		return nil, errors.New("reconciliation blocked by RPC in-flight barrier created during acquisition")
	}
	// Iter795: a transaction may wait for a competing SQLite writer after
	// computing its expiry. Never commit a lease already expired at commit time.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !expires.After(time.Now().UTC()) {
		return nil, errors.New("reconciliation fence acquisition expired before commit")
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &ReconciliationFence{Generation: generation + 1, Owner: owner, ExpiresAt: expires}, nil
}

// RenewReconciliationFence extends a live lease only for its exact token.
// Never compare RFC3339Nano strings lexicographically: optional fractional
// seconds make their ordering differ from chronological ordering.
func (s *Store) RenewReconciliationFence(ctx context.Context, token ReconciliationFence, ttl time.Duration) (*ReconciliationFence, error) {
	if s == nil || s.db == nil || ctx == nil {
		return nil, errors.New("reconciliation fence renewal requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validFenceInput(token.Owner, ttl) || token.Generation <= 0 || token.ExpiresAt.IsZero() {
		return nil, errors.New("invalid reconciliation fence token")
	}
	// Iter1854: retry transient SQLite contention with a fresh transaction.
	// Every attempt rechecks the durable owner, epoch and expiry; stale
	// authority errors remain terminal and cannot be retried into success.
	var renewed *ReconciliationFence
	err := retryBusyFenceOperation791(ctx, func() error {
		var attemptErr error
		renewed, attemptErr = s.renewReconciliationFenceOnce1854(ctx, token, ttl)
		return attemptErr
	})
	if err != nil {
		return nil, err
	}
	return renewed, nil
}

func (s *Store) renewReconciliationFenceOnce1854(ctx context.Context, token ReconciliationFence, ttl time.Duration) (*ReconciliationFence, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var generation int64
	var owner, expiry string
	var generationType, ownerType, expiryType string
	if err := tx.QueryRowContext(ctx, `SELECT generation,owner,expires_at,typeof(generation),typeof(owner),typeof(expires_at) FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner, &expiry, &generationType, &ownerType, &expiryType); err != nil {
		return nil, err
	}
	oldExpiry, err := parseStoredFenceExpiry916(expiry)
	now := time.Now().UTC()
	if err != nil || generationType != "integer" || ownerType != "text" || expiryType != "text" || generation != token.Generation || owner != token.Owner || token.ExpiresAt.After(oldExpiry) || !token.ExpiresAt.After(now) || !oldExpiry.After(now) {
		return nil, errors.New("reconciliation fence stale, expired or corrupt")
	}
	nextExpiry := now.Add(ttl)
	if !nextExpiry.After(oldExpiry) {
		return nil, errors.New("reconciliation fence renewal would not extend expiry")
	}
	result, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET expires_at=? WHERE id=1 AND generation=? AND owner=? AND expires_at=?`, nextExpiry.Format(time.RFC3339Nano), generation, owner, expiry)
	if err != nil {
		return nil, err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return nil, errors.New("reconciliation fence concurrently changed")
	}
	if err := verifyFenceWrite2244(ctx, tx, generation, owner, nextExpiry.Format(time.RFC3339Nano)); err != nil {
		return nil, err
	}
	// Iter2912: renewal must not commit a live reconciliation lease alongside
	// a durable RPC broadcast barrier introduced by an out-of-band trigger.
	var inflight int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&inflight); err != nil {
		return nil, fmt.Errorf("recheck RPC barrier during renewal: %w", err)
	}
	if inflight != 0 {
		return nil, errors.New("reconciliation renewal blocked by durable RPC in-flight barrier")
	}
	// Iter795: waiting on a writer lock can consume the remaining lease.
	// Roll back rather than resurrect an owner whose lease has already
	// expired while the renewal transaction was in flight.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !token.ExpiresAt.After(time.Now().UTC()) || !oldExpiry.After(time.Now().UTC()) || !nextExpiry.After(time.Now().UTC()) {
		return nil, errors.New("reconciliation fence expired before renewal commit")
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &ReconciliationFence{Generation: generation, Owner: owner, ExpiresAt: nextExpiry}, nil
}

// ReleaseReconciliationFence clears ownership but preserves the generation.
// The current expiry is parsed as a time value, not compared as text.
func (s *Store) ReleaseReconciliationFence(ctx context.Context, token ReconciliationFence) error {
	if s == nil || s.db == nil || ctx == nil {
		return errors.New("reconciliation fence release requires store and context")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if token.Generation <= 0 || token.ExpiresAt.IsZero() || !validFenceInput(token.Owner, time.Second) {
		return errors.New("invalid reconciliation fence token")
	}
	// Iter1855: retry only BUSY; every attempt rereads the durable token.
	return retryBusyFenceOperation791(ctx, func() error {
		return s.releaseReconciliationFenceOnce1855(ctx, token)
	})
}

func (s *Store) releaseReconciliationFenceOnce1855(ctx context.Context, token ReconciliationFence) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var generation int64
	var owner, expiry string
	var generationType, ownerType, expiryType string
	if err := tx.QueryRowContext(ctx, `SELECT generation,owner,expires_at,typeof(generation),typeof(owner),typeof(expires_at) FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner, &expiry, &generationType, &ownerType, &expiryType); err != nil {
		return err
	}
	oldExpiry, err := parseStoredFenceExpiry916(expiry)
	if err != nil || generationType != "integer" || ownerType != "text" || expiryType != "text" || generation != token.Generation || owner != token.Owner || token.ExpiresAt.After(oldExpiry) || !token.ExpiresAt.After(time.Now().UTC()) || !oldExpiry.After(time.Now().UTC()) {
		return errors.New("reconciliation fence stale, expired or corrupt")
	}
	result, err := tx.ExecContext(ctx, `UPDATE reconciliation_fence SET owner='',expires_at='1970-01-01T00:00:00Z' WHERE id=1 AND generation=? AND owner=? AND expires_at=?`, generation, owner, expiry)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil || n != 1 {
		return errors.New("reconciliation fence concurrently changed")
	}
	if err := verifyFenceWrite2244(ctx, tx, generation, "", "1970-01-01T00:00:00Z"); err != nil {
		return err
	}
	// Iter797: release is not permitted to acknowledge an already expired
	// lease after waiting for SQLite writer contention. The update must roll
	// back instead of reporting successful cleanup for a lost owner.
	if err := ctx.Err(); err != nil {
		return err
	}
	if !token.ExpiresAt.After(time.Now().UTC()) || !oldExpiry.After(time.Now().UTC()) {
		return errors.New("reconciliation fence expired before release commit")
	}
	return tx.Commit()
}

// ValidateReconciliationFenceTx must be called inside a write transaction,
// immediately before any future state transition guarded by this lease.
func ValidateReconciliationFenceTx(ctx context.Context, tx *sql.Tx, token ReconciliationFence) error {
	if ctx == nil || tx == nil || token.Generation <= 0 || token.ExpiresAt.IsZero() || !validFenceInput(token.Owner, time.Second) {
		return errors.New("invalid reconciliation fence token or transaction")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var generation int64
	var owner, expiry string
	var generationType, ownerType, expiryType string
	if err := tx.QueryRowContext(ctx, `SELECT generation,owner,expires_at,typeof(generation),typeof(owner),typeof(expires_at) FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner, &expiry, &generationType, &ownerType, &expiryType); err != nil {
		return err
	}
	until, err := parseStoredFenceExpiry916(expiry)
	if err != nil || generationType != "integer" || ownerType != "text" || expiryType != "text" || generation != token.Generation || owner != token.Owner || token.ExpiresAt.After(until) || !token.ExpiresAt.After(time.Now().UTC()) || !until.After(time.Now().UTC()) {
		return errors.New("reconciliation fence stale or expired")
	}
	// Iter1849: a read-only preflight is advisory, but it must not return
	// success when the caller was cancelled while SQLite was reading the
	// authority row. State-changing callers still recheck in their own write
	// transaction; this check only prevents a false successful preflight.
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}
