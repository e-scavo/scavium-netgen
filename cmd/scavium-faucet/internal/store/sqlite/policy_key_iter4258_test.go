package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestPolicy4258DurableReplayConflictAndRevision(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	policy := domain.RuntimePolicy{CooldownSeconds: 42}
	summary := func(domain.RuntimePolicy) string { return "changed" }
	call := func(p domain.RuntimePolicy, key string) error {
		return s.AdminRuntimePolicyWithAuditKey(ctx, false, p, "operator", key, summary)
	}
	if err := call(policy, "policy4258"); err != nil {
		t.Fatal(err)
	}
	if err := call(policy, "policy4258"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='set_runtime_policy'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit=%d %v", n, err)
	}
	if err := call(domain.RuntimePolicy{CooldownSeconds: 43}, "policy4258"); !errors.Is(err, ErrAdminPolicyRequestKeyConflict) {
		t.Fatalf("payload conflict: %v", err)
	}
	// A legacy unkeyed mutation must invalidate the old receipt even when the policy is identical.
	if err := s.SetRuntimePolicyWithAudit(ctx, policy, "operator", summary); err != nil {
		t.Fatal(err)
	}
	if err := call(policy, "policy4258"); !errors.Is(err, ErrAdminPolicyReplayStateConflict) {
		t.Fatalf("stale replay: %v", err)
	}
}

func TestPolicy4259LedgerFailureRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	policy := domain.RuntimePolicy{CooldownSeconds: 11}
	summary := func(domain.RuntimePolicy) string { return "changed" }
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail4259 BEFORE INSERT ON admin_runtime_policy_request_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminRuntimePolicyWithAuditKey(ctx, false, policy, "operator", "key4259", summary); err == nil {
		t.Fatal("expected ledger failure")
	}
	got, err := s.GetRuntimePolicy(ctx)
	if err != nil || got.CooldownSeconds != 0 {
		t.Fatalf("rollback: %+v %v", got, err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='set_runtime_policy'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("audit rollback=%d %v", n, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail4259`); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminRuntimePolicyWithAuditKey(ctx, false, policy, "operator", "key4259", summary); err != nil {
		t.Fatal(err)
	}
}

func TestPolicy4262ReceiptsImmutableAndMigrationsReapply(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if err := s.AdminRuntimePolicyWithAuditKey(ctx, false, domain.RuntimePolicy{CooldownSeconds: 1}, "operator", "key4262", func(domain.RuntimePolicy) string { return "changed" }); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`UPDATE admin_runtime_policy_request_results SET payload_digest='x' WHERE request_key='key4262'`,
		`DELETE FROM admin_runtime_policy_request_results WHERE request_key='key4262'`,
	} {
		if _, err := s.db.ExecContext(ctx, q); err == nil {
			t.Fatalf("receipt mutation unexpectedly allowed: %s", q)
		}
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("reapply: %v", err)
	}
	if err := s.AdminRuntimePolicyWithAuditKey(ctx, false, domain.RuntimePolicy{CooldownSeconds: 1}, "operator", "key4262", func(domain.RuntimePolicy) string { return "changed" }); err != nil {
		t.Fatalf("replay: %v", err)
	}
}
