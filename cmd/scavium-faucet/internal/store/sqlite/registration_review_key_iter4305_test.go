package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestRegistration4305DurableReviewReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "review-key-4305", TokenID: "token-key-4305", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		got, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC(), "key-4305")
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != domain.TokenRegistrationRejected {
			t.Fatalf("status %s", got.Status)
		}
	}
	if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationApproved, "invalid", "operator", time.Now().UTC(), "key-4305"); !errors.Is(err, ErrRegistrationReviewKeyConflict4305) {
		t.Fatalf("key reuse: %v", err)
	}
	var n int
	for _, q := range []string{`SELECT COUNT(*) FROM admin_registration_review_results WHERE actor='operator'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target='review-key-4305'`} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("count %d for %s", n, q)
		}
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM admin_registration_review_results`); err == nil {
		t.Fatal("receipt deleted")
	}
}

func TestRegistration4307KeyedApprovalRollbackAndReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "approve-key-4307", TokenID: "token-key-4307", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail_review_4307 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_registration_review' BEGIN SELECT RAISE(ABORT,'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationApproved, "valid", "operator", time.Now().UTC(), "approve-4307"); err == nil {
		t.Fatal("approved without audit")
	}
	var n int
	for _, q := range []string{`SELECT COUNT(*) FROM faucet_tokens WHERE id='token-key-4307'`, `SELECT COUNT(*) FROM admin_registration_review_results WHERE request_key='approve-4307'`} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("partial write: %s = %d", q, n)
		}
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail_review_4307`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		got, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationApproved, "valid", "operator", time.Now().UTC(), "approve-4307")
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != domain.TokenRegistrationApproved {
			t.Fatalf("status %s", got.Status)
		}
	}
	for _, q := range []string{`SELECT COUNT(*) FROM faucet_tokens WHERE id='token-key-4307'`, `SELECT COUNT(*) FROM admin_registration_review_results WHERE request_key='approve-4307'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target='approve-key-4307'`} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("duplicate: %s = %d", q, n)
		}
	}
}
