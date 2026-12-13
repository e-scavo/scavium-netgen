package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A lost HTTP response after commit must not create another mode transition.
// A new Store simulates a restarted worker with no in-memory request state.
func TestMode4280LostResponseAfterCommitAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mode.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	entry := domain.AdminAuditEntry{Action: "set_mode", Actor: "operator", Target: "faucet", Detail: "maintenance", CreatedAt: "2026-11-28T12:00:00Z"}
	ctx := context.Background()
	status, err := s.AppendFaucetModeWithRequestKey(ctx, 0, entry, "lost-response-4280")
	if err != nil || status != "committed" {
		t.Fatalf("initial: %s %v", status, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	version, err := s.LatestAuditedFaucetModeVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	status, err = s.AppendFaucetModeWithRequestKey(ctx, version, entry, "lost-response-4280")
	if err != nil || status != "replay" {
		t.Fatalf("recovery: %s %v", status, err)
	}
	var audits, receipts int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='set_mode'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_mode_request_results`).Scan(&receipts); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || receipts != 1 {
		t.Fatalf("audits=%d receipts=%d", audits, receipts)
	}
	// A later mode transition must invalidate the old receipt even if it is
	// subsequently restored to the same mode value.
	next := entry
	next.Detail = "active"
	status, err = s.AppendFaucetModeWithRequestKey(ctx, version, next, "second-4280")
	if err != nil || status != "committed" {
		t.Fatalf("next: %s %v", status, err)
	}
	version, err = s.LatestAuditedFaucetModeVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	status, err = s.AppendFaucetModeWithRequestKey(ctx, version, entry, "third-4280")
	if err != nil || status != "committed" {
		t.Fatalf("restore: %s %v", status, err)
	}
	status, err = s.AppendFaucetModeWithRequestKey(ctx, version, entry, "lost-response-4280")
	if err != nil || status != "stale" {
		t.Fatalf("stale receipt: %s %v", status, err)
	}
}
