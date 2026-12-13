package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A failing audit writer must roll back the review, token creation and status
// transition as one transaction, even when the approval would otherwise pass.
func TestLifecycle1164ReviewAuditFailureRollsBackApproval(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "review-1164", TokenID: "token-1164", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER block_review_1164 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_registration_review' BEGIN SELECT RAISE(ABORT,'blocked audit'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "reviewed", "operator", time.Now().UTC()); err == nil {
		t.Fatal("approval survived failed audit")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, "SELECT status FROM token_registrations WHERE id=?", reg.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "pending" {
		t.Fatalf("status committed without audit: %s", status)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM faucet_tokens WHERE id=?", reg.TokenID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("token committed without audit")
	}
	if _, err := s.db.ExecContext(ctx, "DROP TRIGGER block_review_1164"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "reviewed", "operator", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target=?", reg.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected one audit after retry, got %d", n)
	}
}
