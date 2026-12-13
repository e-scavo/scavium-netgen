package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"math/big"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A committed decision must remain replayable after the caller loses its response.
func TestRegistration4309LostResponseReplayAndConflictingDecision(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "review-recovery-4309", TokenID: "token-recovery-4309", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC(), "lost-response-4309"); err != nil {
		t.Fatal(err)
	}
	// The first result is deliberately discarded, as if the HTTP connection dropped.
	for i := 0; i < 3; i++ {
		got, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC(), "lost-response-4309")
		if err != nil || got.Status != domain.TokenRegistrationRejected {
			t.Fatalf("replay %d: %v %+v", i, err, got)
		}
	}
	if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationApproved, "valid", "operator", time.Now().UTC(), "lost-response-4309"); !errors.Is(err, ErrRegistrationReviewKeyConflict4305) {
		t.Fatalf("conflicting replay: %v", err)
	}
	for _, q := range []string{`SELECT COUNT(*) FROM admin_registration_review_results WHERE request_key='lost-response-4309'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target='review-recovery-4309'`, `SELECT COUNT(*) FROM faucet_tokens WHERE id='token-recovery-4309'`} {
		var n int
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		want := 1
		if q == `SELECT COUNT(*) FROM faucet_tokens WHERE id='token-recovery-4309'` {
			want = 0
		}
		if n != want {
			t.Fatalf("%s: got %d want %d", q, n, want)
		}
	}
}

// Failure to reserve a durable receipt must roll back the decision and audit.
func TestRegistration4310ReceiptInsertFailureRollsBackDecision(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Add(-time.Second)
	reg := domain.FaucetTokenRegistration{ID: "review-rollback-4310", TokenID: "token-rollback-4310", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 18, AmountWei: big.NewInt(100), Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateTokenRegistration(ctx, reg); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail_receipt_4310 BEFORE INSERT ON admin_registration_review_results BEGIN SELECT RAISE(ABORT,'receipt unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC(), "receipt-4310"); err == nil {
		t.Fatal("decision committed without receipt")
	}
	got, err := s.GetTokenRegistration(ctx, reg.ID)
	if err != nil || got.Status != domain.TokenRegistrationPending {
		t.Fatalf("partial decision: %v %+v", err, got)
	}
	for _, q := range []string{`SELECT COUNT(*) FROM admin_registration_review_results WHERE request_key='receipt-4310'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_review' AND target='review-rollback-4310'`} {
		var n int
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 0 {
			t.Fatalf("partial receipt/audit: %d %v", n, err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail_receipt_4310`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReviewTokenRegistrationAtomicKey4305(ctx, reg.ID, domain.TokenRegistrationRejected, "invalid", "operator", time.Now().UTC(), "receipt-4310"); err != nil {
		t.Fatal(err)
	}
}
