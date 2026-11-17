package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Invalid privileged inputs must fail before SQL writes, not succeed as silent no-ops.
func TestAuthorityAudit848RejectsInvalidTargetsAndFormatters(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	cases := []struct {
		name string
		run  func() error
	}{
		{"blocklist-remove-empty", func() error { return s.AdminBlocklistRemoveWithAudit(ctx, abuse.KeyTypeIP, "  ", "admin") }},
		{"claim-retry-empty", func() error { _, err := s.AdminRetryClaimWithAudit(ctx, " \t ", "admin"); return err }},
		{"claim-cancel-empty", func() error { _, err := s.AdminCancelClaimWithAudit(ctx, "\n", "admin"); return err }},
		{"policy-set-no-formatter", func() error { return s.SetRuntimePolicyWithAudit(ctx, domain.RuntimePolicy{}, "admin", nil) }},
		{"policy-clear-no-formatter", func() error { return s.ClearRuntimePolicyWithAudit(ctx, "admin", nil) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.run(); err == nil {
				t.Fatal("invalid administrative operation accepted")
			}
			var n int
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs").Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 0 {
				t.Fatalf("unexpected audit writes: %d", n)
			}
			if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_blocklist").Scan(&n); err != nil {
				t.Fatal(err)
			}
			if n != 0 {
				t.Fatalf("unexpected blocklist writes: %d", n)
			}
		})
	}
}
