package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"strings"
	"testing"
)

// Administrative writes must not accept an empty audit actor, even when the
// underlying SQL operation would otherwise be a no-op.
func TestAuthorityAudit846RejectsMissingActorWithoutWrites(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, actor := range []string{"", "  ", "\t\n"} {
		t.Run("actor-"+strings.ReplaceAll(strings.TrimSpace(actor), " ", "_"), func(t *testing.T) {
			cases := []struct {
				name string
				run  func() error
			}{
				{"blocklist-add", func() error { return s.AdminBlocklistAddWithAudit(ctx, abuse.KeyTypeIP, "1.2.3.4", "reason", actor) }},
				{"blocklist-remove", func() error { return s.AdminBlocklistRemoveWithAudit(ctx, abuse.KeyTypeIP, "1.2.3.4", actor) }},
				{"policy-set", func() error {
					return s.SetRuntimePolicyWithAudit(ctx, domain.RuntimePolicy{}, actor, func(domain.RuntimePolicy) string { return "old" })
				}},
				{"policy-clear", func() error {
					return s.ClearRuntimePolicyWithAudit(ctx, actor, func(domain.RuntimePolicy) string { return "old" })
				}},
				{"claim-retry", func() error { _, err := s.AdminRetryClaimWithAudit(ctx, "claim", actor); return err }},
				{"claim-cancel", func() error { _, err := s.AdminCancelClaimWithAudit(ctx, "claim", actor); return err }},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					if err := tc.run(); err == nil {
						t.Fatal("missing actor accepted")
					}
				})
			}
		})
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
}
