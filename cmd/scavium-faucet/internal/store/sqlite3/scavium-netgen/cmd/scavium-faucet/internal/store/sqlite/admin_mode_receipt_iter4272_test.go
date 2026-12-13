package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestMode4272ReceiptAtomicReplayAndStale(t *testing.T) {
	db, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	entry := domain.AdminAuditEntry{Action: "set_mode", Actor: "operator", Target: "faucet", Detail: "paused", CreatedAt: "2026-11-28T12:00:00Z"}
	check := func(expected int64, key, want string) {
		t.Helper()
		got, err := db.AppendFaucetModeWithRequestKey(ctx, expected, entry, key)
		if err != nil || got != want {
			t.Fatalf("status=%s err=%v want=%s", got, err, want)
		}
	}
	check(0, "req-1", "committed")
	check(0, "req-1", "replay")
	entry.Detail = "active"
	check(0, "req-1", "conflict")
	entry.Detail = "paused"
	check(0, "req-2", "conflict")
	version, err := db.LatestAuditedFaucetModeVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	entry.Detail = "active"
	check(version, "req-2", "committed")
	entry.Detail = "paused"
	check(0, "req-1", "stale")
	audits, err := db.ListAdminAudit(ctx, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 2 {
		t.Fatalf("audits=%d want 2", len(audits))
	}
}

func TestMode4274ReceiptCannotBeRewrittenOrDeleted(t *testing.T) {
	db, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	entry := domain.AdminAuditEntry{Action: "set_mode", Actor: "operator", Target: "faucet", Detail: "paused", CreatedAt: "2026-11-28T12:00:00Z"}
	if status, err := db.AppendFaucetModeWithRequestKey(ctx, 0, entry, "immutable-key"); err != nil || status != "committed" {
		t.Fatalf("status %q err %v", status, err)
	}
	if _, err := db.db.ExecContext(ctx, `UPDATE admin_mode_request_results SET requested_mode='active' WHERE request_key='immutable-key'`); err == nil {
		t.Fatal("receipt UPDATE succeeded")
	}
	if _, err := db.db.ExecContext(ctx, `DELETE FROM admin_mode_request_results WHERE request_key='immutable-key'`); err == nil {
		t.Fatal("receipt DELETE succeeded")
	}
	if status, err := db.AppendFaucetModeWithRequestKey(ctx, 0, entry, "immutable-key"); err != nil || status != "replay" {
		t.Fatalf("receipt lost: %s %v", status, err)
	}
}
