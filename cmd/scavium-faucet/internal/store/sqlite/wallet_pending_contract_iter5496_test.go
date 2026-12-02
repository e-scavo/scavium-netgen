package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
)

// All three SQLite registration writers classify an existing pending token as
// a durable business conflict, while ensuring the challenge path rolls back.
func TestWalletRegistration5496PendingConflictAcrossSQLiteWriters(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	makeReg := func(id string) domain.FaucetTokenRegistration {
		return domain.FaucetTokenRegistration{ID: id, TokenID: "pending-token-5496", Symbol: "T5496", Name: "Pending", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(1), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	}
	audit := func(id string) domain.AdminAuditEntry {
		return domain.AdminAuditEntry{Action: "token_registration_submit", Actor: owner.Hex(), Target: id, Detail: "pending-token-5496", CreatedAt: now.Format(time.RFC3339)}
	}
	if _, err := s.CreateTokenRegistrationWithAudit(ctx, makeReg("first-5496"), audit("first-5496")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTokenRegistration(ctx, makeReg("direct-5496")); !errors.Is(err, domain.ErrTokenRegistrationPending) {
		t.Fatalf("direct error %v", err)
	}
	if _, err := s.CreateTokenRegistrationWithAudit(ctx, makeReg("audit-5496"), audit("audit-5496")); !errors.Is(err, domain.ErrTokenRegistrationPending) {
		t.Fatalf("audited error %v", err)
	}
	challenge := faucet.WalletChallenge{ID: "wch-5496", Address: owner, Nonce: "random-nonce-5496", Message: "signed", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	ev := chain.AuthorityEvidence{ChainID: 31337, Block: 50, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Pending", Symbol: "T5496", Decimals: 18, VerifiedAt: now}
	verified := makeReg("verified-5496")
	verified.WalletChallengeID = challenge.ID
	if _, err := s.CreateVerifiedTokenRegistrationWithChallenge(ctx, verified, ev, now); !errors.Is(err, domain.ErrTokenRegistrationPending) {
		t.Fatalf("verified error %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, challenge.ID, owner, now); err != nil {
		t.Fatalf("verified conflict consumed challenge: %v", err)
	}
	for _, id := range []string{"direct-5496", "audit-5496", "verified-5496"} {
		if _, err := s.GetTokenRegistration(ctx, id); !errors.Is(err, domain.ErrNotFound) {
			t.Fatalf("unexpected registration %q: %v", id, err)
		}
	}
	var regs, audits int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM token_registrations WHERE token_id='pending-token-5496'`).Scan(&regs); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_registration_submit'`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if regs != 1 || audits != 1 {
		t.Fatalf("rollback failed: regs=%d audits=%d", regs, audits)
	}
}
