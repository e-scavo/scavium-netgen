package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A failed review must be invisible to an independent connection, and the
// independent reviewer must be able to retry without duplicate token/audit.
func TestLifecycle1168AuditRollbackVisibleAcrossConnections(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "review-1168", TokenID: "token-1168", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER block_review_1168 BEFORE INSERT ON admin_audit_logs WHEN NEW.action='token_registration_review' BEGIN SELECT RAISE(ABORT,'blocked audit'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "reviewed", "operator", time.Now().UTC()); err == nil {
		t.Fatal("review survived failed audit")
	}
	var status string
	var tokens, audits int
	verify := func(wantStatus string, wantTokens, wantAudits int) {
		t.Helper()
		if err := second.db.QueryRowContext(ctx, "SELECT status FROM token_registrations WHERE id=?", reg.ID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if err := second.db.QueryRowContext(ctx, "SELECT count(*) FROM faucet_tokens WHERE id=?", reg.TokenID).Scan(&tokens); err != nil {
			t.Fatal(err)
		}
		if err := second.db.QueryRowContext(ctx, "SELECT count(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target=?", reg.ID).Scan(&audits); err != nil {
			t.Fatal(err)
		}
		if status != wantStatus || tokens != wantTokens || audits != wantAudits {
			t.Fatalf("status=%s tokens=%d audits=%d; expected %s/%d/%d", status, tokens, audits, wantStatus, wantTokens, wantAudits)
		}
	}
	verify("pending", 0, 0)
	if _, err := s.db.ExecContext(ctx, "DROP TRIGGER block_review_1168"); err != nil {
		t.Fatal(err)
	}
	if _, err := second.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationApproved, "reviewed", "operator", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	verify("approved", 1, 1)
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, reg.ID, domain.TokenRegistrationRejected, "late", "operator", time.Now().UTC()); err == nil {
		t.Fatal("terminal review overwritten")
	}
	verify("approved", 1, 1)
}
