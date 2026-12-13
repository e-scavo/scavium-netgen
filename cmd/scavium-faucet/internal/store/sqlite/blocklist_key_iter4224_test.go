package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

func TestBlocklist4224DurableReplayConflictRollback(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	kt := abuse.KeyTypeIP
	call := func(add bool, key, reason string) error {
		return s.AdminBlocklistWithAuditKey(ctx, add, kt, "203.0.113.44", reason, "operator", key)
	}
	if err := call(true, "key4224", "reason"); err != nil {
		t.Fatal(err)
	}
	if err := call(true, "key4224", "reason"); err != nil {
		t.Fatal(err)
	}
	if err := call(true, "key4224", "other"); !errors.Is(err, ErrBlocklistRequestKeyConflict) {
		t.Fatalf("payload collision %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='blocklist_add' AND actor='operator'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit %d %v", n, err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail4224 BEFORE INSERT ON admin_blocklist_request_results BEGIN SELECT RAISE(ABORT,'fail ledger'); END`); err != nil {
		t.Fatal(err)
	}
	if err := call(false, "remove4224", ""); err == nil {
		t.Fatal("expected ledger rollback")
	}
	blocked, _, err := s.IsBlocked(ctx, kt, "203.0.113.44")
	if err != nil || !blocked {
		t.Fatalf("rollback state %v %v", blocked, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail4224`); err != nil {
		t.Fatal(err)
	}
	if err := call(false, "remove4224", ""); err != nil {
		t.Fatal(err)
	}
	if err := call(false, "remove4224", ""); err != nil {
		t.Fatal(err)
	}
	if err := call(true, "new4224", "changed"); err != nil {
		t.Fatal(err)
	}
	if err := call(false, "remove4224", ""); !errors.Is(err, ErrBlocklistReplayStateConflict) {
		t.Fatalf("stale replay %v", err)
	}
}
