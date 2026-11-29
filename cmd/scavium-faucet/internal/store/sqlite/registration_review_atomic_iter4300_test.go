package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

// A rejected registration is a durable administrative mutation: its decision
// must not survive if the audit writer fails, and a retry must be possible.
func TestRegistration4300RejectAuditFailureIsAtomic(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "reject-4300", TokenID: "reject-token-4300", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_review_audit_4300 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_registration_review' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC()); err == nil {
		t.Fatal("rejection committed without audit")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM token_registrations WHERE id=?`, reg.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.TokenRegistrationPending) {
		t.Fatalf("status after failed audit: %s", status)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_review_audit_4300`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target=?`, reg.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("audit count = %d, want 1", n)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC()); err == nil {
		t.Fatal("unkeyed repeated review unexpectedly accepted")
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target=?`, reg.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("duplicate audit after repeated review: %d", n)
	}
}
