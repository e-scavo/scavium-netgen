package sqlite

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

type canonicalLeaseOwnerContext2950 struct{}

// ErrCanonicalAuditBusy2948 indicates another process owns the bounded RPC cycle.
var ErrCanonicalAuditBusy2948 = errors.New("canonical audit cycle already leased")

// acquireCanonicalAuditLease2948 serializes RPC inspection across processes using
// a durable SQLite lease. A crashed process can be superseded after expiry.
// Each cycle is bounded to 45s, below the 120s lease TTL. The cursor's
// transaction-level CAS remains the final defense against stale writers.
func (s *Store) acquireCanonicalAuditLease2948(ctx context.Context) (string, error) {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_audit_lease_2948 (id INTEGER PRIMARY KEY CHECK(id=1), owner TEXT NOT NULL, expires_unix INTEGER NOT NULL)`); err != nil {
		return "", err
	}
	var token [24]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", err
	}
	owner := hex.EncodeToString(token[:])
	now := time.Now().Unix()
	res, err := s.db.ExecContext(ctx, `INSERT INTO canonical_audit_lease_2948(id,owner,expires_unix) VALUES(1,?,?) ON CONFLICT(id) DO UPDATE SET owner=excluded.owner,expires_unix=excluded.expires_unix WHERE canonical_audit_lease_2948.expires_unix <= ?`, owner, now+120, now)
	if err != nil {
		return "", err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return "", err
	}
	if n != 1 {
		return "", ErrCanonicalAuditBusy2948
	}
	return owner, nil
}

func (s *Store) releaseCanonicalAuditLease2948(owner string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := s.db.ExecContext(ctx, `DELETE FROM canonical_audit_lease_2948 WHERE id=1 AND owner=?`, owner)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("canonical audit lease no longer owned at release")
	}
	return nil
}

// RunCanonicalAuditCycleLeased2948 is the production entry point for a
// bounded, cross-process exclusive canonical inspection. It never changes
// claims or schedules retransmission.
func (s *Store) RunCanonicalAuditCycleLeased2948(ctx context.Context, rpc confirmationCanonicalReader2937, limit int) (count int, err error) {
	if s == nil || s.db == nil || rpc == nil || limit < 1 || limit > 1000 {
		return 0, errors.New("invalid canonical audit cycle")
	}
	owner, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil {
		return 0, err
	}
	// A release failure is part of the cycle outcome. Record health only after
	// attempting release, otherwise the dashboard could report a successful
	// cycle whose lease cleanup failed.
	bounded, cancel := context.WithTimeout(ctx, 45*time.Second)
	count, err = s.RunCanonicalAuditCycle2942(context.WithValue(bounded, canonicalLeaseOwnerContext2950{}, owner), rpc, limit)
	cancel()
	if releaseErr := s.releaseCanonicalAuditLease2948(owner); releaseErr != nil {
		err = errors.Join(err, fmt.Errorf("release canonical audit lease: %w", releaseErr))
	}
	if healthErr := s.recordCanonicalAuditHealth2958(owner, count, err); healthErr != nil {
		err = errors.Join(err, fmt.Errorf("record canonical audit health: %w", healthErr))
	}
	return count, err
}
