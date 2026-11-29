package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Approval creates a spendable token, so audit failure must roll back BOTH
// token creation and the registration decision, not just the audit entry.
func TestRegistration4302ApprovalAuditFailureRollsBackToken(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "approve-4302", TokenID: "approved-token-4302", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER approval_audit_4302 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_registration_review' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "valid", "operator", time.Now().UTC()); err == nil {
		t.Fatal("approval succeeded without audit")
	}
	assertState := func(status string, tokens, audits int) {
		t.Helper()
		var got string
		var n, m int
		if err := s.db.QueryRowContext(ctx, `SELECT status FROM token_registrations WHERE id=?`, reg.ID).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens WHERE id=?`, reg.TokenID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target=?`, reg.ID).Scan(&m); err != nil {
			t.Fatal(err)
		}
		if got != status || n != tokens || m != audits {
			t.Fatalf("status=%s tokens=%d audits=%d; want %s,%d,%d", got, n, m, status, tokens, audits)
		}
	}
	assertState(string(domain.TokenRegistrationPending), 0, 0)
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER approval_audit_4302`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "valid", "operator", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	assertState(string(domain.TokenRegistrationApproved), 1, 1)
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "valid", "operator", time.Now().UTC()); err == nil {
		t.Fatal("duplicate unkeyed approval succeeded")
	}
	assertState(string(domain.TokenRegistrationApproved), 1, 1)
}

// A second pending registration for the same token is rejected at intake,
// before an operator can accidentally approve two competing submissions.
func TestRegistration4303DuplicatePendingRegistrationRejected(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	mk := func(id string) domain.FaucetTokenRegistration {
		return domain.FaucetTokenRegistration{ID: id, TokenID: "shared-token-4303", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	}
	if _, err := s.CreateTokenRegistration(ctx, mk("first-4303")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTokenRegistration(ctx, mk("second-4303")); err == nil {
		t.Fatal("duplicate pending registration accepted")
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM token_registrations WHERE token_id=?`, "shared-token-4303").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("registrations=%d, want 1", n)
	}
}
