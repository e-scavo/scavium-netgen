package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestAdmin4474ModeAndReviewRejectAmbiguousKeys(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "admin4474.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	entry := domain.AdminAuditEntry{Action: "set_mode", Actor: "operator", Target: "faucet", Detail: "paused", CreatedAt: "2026-11-28T12:00:00Z"}
	for _, key := range []string{" key", "key ", "key,comma", "key\nline", "", string(make([]byte, 129))} {
		if status, err := s.AppendFaucetModeWithRequestKey(ctx, 0, entry, key); err == nil {
			t.Fatalf("mode accepted invalid key %q status %q", key, status)
		}
		if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, "missing", domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC(), key); err == nil {
			t.Fatalf("review accepted invalid key %q", key)
		}
	}
	for _, query := range []string{`SELECT COUNT(*) FROM admin_mode_request_results`, `SELECT COUNT(*) FROM admin_registration_review_results`, `SELECT COUNT(*) FROM admin_audit_logs`} {
		var n int
		if err := s.db.QueryRowContext(ctx, query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("side effect %s: %d", query, n)
		}
	}
	if status, err := s.AppendFaucetModeWithRequestKey(ctx, 0, entry, "valid-4474"); err != nil || status != "committed" {
		t.Fatalf("valid mode: %s %v", status, err)
	}
	if status, err := s.AppendFaucetModeWithRequestKey(ctx, 0, entry, "valid-4474"); err != nil || status != "replay" {
		t.Fatalf("valid replay: %s %v", status, err)
	}
}
