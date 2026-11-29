package sqlite

import (
	"context"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// TestAdmin4469DirectKeyBoundaryAcrossMutations ensures direct store callers
// cannot alias malformed idempotency keys that HTTP would reject.
func TestAdmin4469DirectKeyBoundaryAcrossMutations(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "admin4469", Name: "Boundary", Scope: domain.CampaignScopePublic}, "operator"); err != nil {
		t.Fatal(err)
	}
	invitation := domain.InvitationCode{Code: "invite4469", CampaignID: "admin4469", MaxUses: 2, Enabled: true}
	policy := domain.RuntimePolicy{CooldownSeconds: 17}
	summarize := func(domain.RuntimePolicy) string { return "changed" }
	for _, key := range []string{"", " key4469", "key4469 ", "key,4469", "key\n4469", "key\t4469", "key\x7f4469", strings.Repeat("a", 129)} {
		if _, err := s.CreateInvitationCodeWithAuditKey(ctx, invitation, "operator", key); err == nil {
			t.Fatalf("invitation accepted %q", key)
		}
		if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "203.0.113.69", "test", "operator", key); err == nil {
			t.Fatalf("blocklist accepted %q", key)
		}
		if err := s.AdminRuntimePolicyWithAuditKey(ctx, false, policy, "operator", key, summarize); err == nil {
			t.Fatalf("policy accepted %q", key)
		}
		if err := s.AdminClaimControlWithAuditKey(ctx, false, "claim4469", "operator", key); err == nil {
			t.Fatalf("claim control accepted %q", key)
		}
	}
	for _, query := range []string{
		`SELECT COUNT(*) FROM invitation_codes WHERE code='invite4469'`,
		`SELECT COUNT(*) FROM admin_invitation_request_results WHERE actor='operator'`,
		`SELECT COUNT(*) FROM admin_blocklist_request_results WHERE actor='operator'`,
		`SELECT COUNT(*) FROM admin_runtime_policy_request_results WHERE actor='operator'`,
		`SELECT COUNT(*) FROM admin_claim_control_results WHERE actor='operator'`,
		`SELECT COUNT(*) FROM admin_audit_logs WHERE action IN ('invitation_create','blocklist_add','set_runtime_policy','cancel_claim')`,
	} {
		var n int
		if err := s.db.QueryRowContext(ctx, query).Scan(&n); err != nil || n != 0 {
			t.Fatalf("unexpected effects %s count=%d err=%v", query, n, err)
		}
	}
	if _, err := s.CreateInvitationCodeWithAuditKey(ctx, invitation, "operator", "valid4469"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateInvitationCodeWithAuditKey(ctx, invitation, "operator", "valid4469"); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "203.0.113.69", "test", "operator", "block4469"); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, "203.0.113.69", "test", "operator", "block4469"); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminRuntimePolicyWithAuditKey(ctx, false, policy, "operator", "policy4469", summarize); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminRuntimePolicyWithAuditKey(ctx, false, policy, "operator", "policy4469", summarize); err != nil {
		t.Fatal(err)
	}
}
