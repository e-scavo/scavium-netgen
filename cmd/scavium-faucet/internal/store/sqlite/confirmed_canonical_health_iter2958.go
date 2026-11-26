package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// CanonicalAuditHealth2958 exposes operational progress, not a claim about
// blockchain finality. A failed RPC cycle leaves its error and timestamp visible.
type CanonicalAuditHealth2958 struct {
	LastAttemptUnix  int64  `json:"last_attempt_unix"`
	LastSuccessUnix  int64  `json:"last_success_unix"`
	LastFailureUnix  int64  `json:"last_failure_unix"`
	LastCount        int    `json:"last_count"`
	Successes        int64  `json:"successes"`
	Failures         int64  `json:"failures"`
	LastError        string `json:"last_error,omitempty"`
	Cursor           string `json:"cursor"`
	LeaseActive      bool   `json:"lease_active"`
	LeaseExpiresUnix int64  `json:"lease_expires_unix"`
}

func (s *Store) ensureCanonicalAuditHealth2958(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("nil canonical audit store")
	}
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS canonical_audit_health_2958 (id INTEGER PRIMARY KEY CHECK(id=1), last_attempt_unix INTEGER NOT NULL DEFAULT 0, last_success_unix INTEGER NOT NULL DEFAULT 0, last_failure_unix INTEGER NOT NULL DEFAULT 0, last_count INTEGER NOT NULL DEFAULT 0, successes INTEGER NOT NULL DEFAULT 0, failures INTEGER NOT NULL DEFAULT 0, last_error TEXT NOT NULL DEFAULT '')`)
	return err
}

func (s *Store) recordCanonicalAuditHealth2958(owner string, count int, cycleErr error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.ensureCanonicalAuditHealth2958(ctx); err != nil {
		return err
	}
	now := time.Now().Unix()
	if cycleErr != nil {
		msg := cycleErr.Error()
		if len(msg) > 512 {
			msg = msg[:512]
		}
		_, err := s.db.ExecContext(ctx, `INSERT INTO canonical_audit_health_2958(id,last_attempt_unix,last_failure_unix,failures,last_error) VALUES(1,?,?,1,?) ON CONFLICT(id) DO UPDATE SET last_attempt_unix=excluded.last_attempt_unix,last_failure_unix=excluded.last_failure_unix,failures=failures+1,last_error=excluded.last_error`, now, now, msg)
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO canonical_audit_health_2958(id,last_attempt_unix,last_success_unix,last_count,successes,last_error) VALUES(1,?,?,?,1,'') ON CONFLICT(id) DO UPDATE SET last_attempt_unix=excluded.last_attempt_unix,last_success_unix=excluded.last_success_unix,last_count=excluded.last_count,successes=successes+1,last_error=''`, now, now, count)
	return err
}

// CanonicalAuditHealth2958 is a read-only administrative snapshot. The lease
// and cursor tables may not exist before the first audit; absence is normal.
func (s *Store) CanonicalAuditHealth2958(ctx context.Context) (CanonicalAuditHealth2958, error) {
	var out CanonicalAuditHealth2958
	if err := s.ensureCanonicalAuditHealth2958(ctx); err != nil {
		return out, err
	}
	err := s.db.QueryRowContext(ctx, `SELECT last_attempt_unix,last_success_unix,last_failure_unix,last_count,successes,failures,last_error FROM canonical_audit_health_2958 WHERE id=1`).Scan(&out.LastAttemptUnix, &out.LastSuccessUnix, &out.LastFailureUnix, &out.LastCount, &out.Successes, &out.Failures, &out.LastError)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return out, err
	}
	var cursor string
	if err := s.db.QueryRowContext(ctx, `SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&cursor); err == nil {
		out.Cursor = cursor
	} else if !isMissingCanonicalHealthTable2958(err) && !errors.Is(err, sql.ErrNoRows) {
		return out, err
	}
	var leaseOwner string
	err = s.db.QueryRowContext(ctx, `SELECT owner,expires_unix FROM canonical_audit_lease_2948 WHERE id=1`).Scan(&leaseOwner, &out.LeaseExpiresUnix)
	if err != nil && !isMissingCanonicalHealthTable2958(err) && !errors.Is(err, sql.ErrNoRows) {
		return out, err
	}
	out.LeaseActive = leaseOwner != "" && out.LeaseExpiresUnix > time.Now().Unix()
	return out, nil
}

func isMissingCanonicalHealthTable2958(err error) bool {
	return err != nil && strings.Contains(err.Error(), "no such table:")
}
