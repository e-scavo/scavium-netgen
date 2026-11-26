package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum"
)

func TestCanonicalCycle2942CursorAndRetry(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	n, err := s.RunCanonicalAuditCycle2942(ctx, auditRPC2937{err: errors.New("offline")}, 1)
	if err == nil || n != 0 {
		t.Fatalf("outage must retain cursor: %d %v", n, err)
	}
	n, err = s.RunCanonicalAuditCycle2942(ctx, auditRPC2937{err: ethereum.NotFound}, 1)
	if err != nil || n != 1 {
		t.Fatalf("first page: %d %v", n, err)
	}
	var cursor string
	if err := s.db.QueryRowContext(ctx, `SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&cursor); err != nil || cursor != id {
		t.Fatalf("cursor %q %v", cursor, err)
	}
	n, err = s.RunCanonicalAuditCycle2942(ctx, auditRPC2937{err: ethereum.NotFound}, 1)
	if err != nil || n != 0 {
		t.Fatalf("end page: %d %v", n, err)
	}
	n, err = s.RunCanonicalAuditCycle2942(ctx, auditRPC2937{err: ethereum.NotFound}, 1)
	if err != nil || n != 1 {
		t.Fatalf("restart pass: %d %v", n, err)
	}
	alerts, err := s.ListCanonicalAlerts2940(ctx, "", 10)
	if err != nil || len(alerts) != 1 || alerts[0].Observations != 2 {
		t.Fatalf("alerts %+v %v", alerts, err)
	}
}
