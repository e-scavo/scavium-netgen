package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
)

// An expired owner must not commit observations even when no replacement
// process has acquired the lease yet. Cursor and alerts must both roll back.
func TestCanonicalLease2965ExpiredOwnerCannotCommit(t *testing.T) {
	s, _ := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	owner, err := s.acquireCanonicalAuditLease2948(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE canonical_audit_lease_2948 SET expires_unix=? WHERE id=1`, time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	stale := context.WithValue(ctx, canonicalLeaseOwnerContext2950{}, owner)
	if n, err := s.RunCanonicalAuditCycle2942(stale, auditRPC2937{err: ethereum.NotFound}, 1); err == nil || n != 0 || !strings.Contains(err.Error(), "ownership lost") {
		t.Fatalf("expired owner accepted: n=%d err=%v", n, err)
	}
	var cursor string
	if err := s.db.QueryRowContext(ctx, `SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&cursor); !errors.Is(err, sql.ErrNoRows) && (err != nil || cursor != "") {
		t.Fatalf("cursor changed: %q %v", cursor, err)
	}
	sum, err := s.CanonicalAlertSummary2956(ctx)
	if err != nil || sum.Total != 0 {
		t.Fatalf("expired owner persisted alert: %+v %v", sum, err)
	}
	if err := s.releaseCanonicalAuditLease2948(owner); err != nil {
		t.Fatal(err)
	}
	if n, err := s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: ethereum.NotFound}, 1); err != nil || n != 1 {
		t.Fatalf("fresh owner failed: n=%d err=%v", n, err)
	}
}
