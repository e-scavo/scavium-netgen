package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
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
	return owner != "" && strings.TrimSpace(owner) == owner && len(owner) <= 256 && ttl > 0 && ttl <= time.Hour
}

// AcquireReconciliationFence atomically obtains or replaces an expired lease.
// A live lease, even one owned by the same caller, cannot be acquired again:
// use RenewReconciliationFence with the exact token instead.
func (s *Store) AcquireReconciliationFence(ctx context.Context, owner string, ttl time.Duration) (*ReconciliationFence, error) {
	if !validFenceInput(owner, ttl) {
		return nil, errors.New("invalid reconciliation fence owner or TTL")
	}
	now := time.Now().UTC()
	expires := now.Add(ttl)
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
	oldExpiry, err := time.Parse(time.RFC3339Nano, existingExpiry)
	if err != nil || generation < 0 || generationType != "integer" || ownerType != "text" || expiryType != "text" || strings.TrimSpace(existingOwner) != existingOwner || len(existingOwner) > 256 || (existingOwner == "" && oldExpiry.After(now)) {
		return nil, errors.New("corrupt reconciliation fence")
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
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &ReconciliationFence{Generation: generation + 1, Owner: owner, ExpiresAt: expires}, nil
}

// RenewReconciliationFence extends a live lease only for its exact token.
// Never compare RFC3339Nano strings lexicographically: optional fractional
// seconds make their ordering differ from chronological ordering.
func (s *Store) RenewReconciliationFence(ctx context.Context, token ReconciliationFence, ttl time.Duration) (*ReconciliationFence, error) {
	if !validFenceInput(token.Owner, ttl) || token.Generation <= 0 {
		return nil, errors.New("invalid reconciliation fence token")
	}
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
	oldExpiry, err := time.Parse(time.RFC3339Nano, expiry)
	now := time.Now().UTC()
	if err != nil || generationType != "integer" || ownerType != "text" || expiryType != "text" || generation != token.Generation || owner != token.Owner || !oldExpiry.After(now) {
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
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &ReconciliationFence{Generation: generation, Owner: owner, ExpiresAt: nextExpiry}, nil
}

// ReleaseReconciliationFence clears ownership but preserves the generation.
// The current expiry is parsed as a time value, not compared as text.
func (s *Store) ReleaseReconciliationFence(ctx context.Context, token ReconciliationFence) error {
	if token.Generation <= 0 || token.Owner == "" {
		return errors.New("invalid reconciliation fence token")
	}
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
	oldExpiry, err := time.Parse(time.RFC3339Nano, expiry)
	if err != nil || generationType != "integer" || ownerType != "text" || expiryType != "text" || generation != token.Generation || owner != token.Owner || !oldExpiry.After(time.Now().UTC()) {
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
	return tx.Commit()
}

// ValidateReconciliationFenceTx must be called inside a write transaction,
// immediately before any future state transition guarded by this lease.
func ValidateReconciliationFenceTx(ctx context.Context, tx *sql.Tx, token ReconciliationFence) error {
	if tx == nil || token.Generation <= 0 || token.Owner == "" {
		return errors.New("invalid reconciliation fence token or transaction")
	}
	var generation int64
	var owner, expiry string
	var generationType, ownerType, expiryType string
	if err := tx.QueryRowContext(ctx, `SELECT generation,owner,expires_at,typeof(generation),typeof(owner),typeof(expires_at) FROM reconciliation_fence WHERE id=1`).Scan(&generation, &owner, &expiry, &generationType, &ownerType, &expiryType); err != nil {
		return err
	}
	until, err := time.Parse(time.RFC3339Nano, expiry)
	if err != nil || generationType != "integer" || ownerType != "text" || expiryType != "text" || generation != token.Generation || owner != token.Owner || !until.After(time.Now().UTC()) {
		return errors.New("reconciliation fence stale or expired")
	}
	return nil
}
