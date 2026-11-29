package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestClaimControl4251ImmutableReceipts(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("claim4251")
	claim.Status = domain.ClaimStatusFailed
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if err := s.AdminClaimControlWithAuditKey(ctx, true, claim.ID, "operator", "key4251"); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		`UPDATE admin_claim_control_results SET result_status='failed' WHERE request_key='key4251'`,
		`DELETE FROM admin_claim_control_results WHERE request_key='key4251'`,
	} {
		if _, err := s.db.ExecContext(ctx, query); err == nil {
			t.Fatalf("receipt mutation unexpectedly allowed: %s", query)
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_claim_control_results WHERE request_key='key4251'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("receipt count=%d: %v", count, err)
	}
	if err := s.AdminClaimControlWithAuditKey(ctx, true, claim.ID, "operator", "key4251"); err != nil {
		t.Fatalf("replay after blocked mutations: %v", err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("migration reapply: %v", err)
	}
}
