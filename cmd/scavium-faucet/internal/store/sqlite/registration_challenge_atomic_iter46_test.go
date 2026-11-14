package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
)

func TestRegistrationChallengeAndAuditRollbackIter46(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	challenge := faucet.WalletChallenge{ID: "wch-iter46", Address: owner, Nonce: "nonce", Message: "signed-message", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := store.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	reg := domain.FaucetTokenRegistration{ID: "reg-iter46", TokenID: "iter46", Symbol: "TEST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), Decimals: 18, AmountWei: big.NewInt(1), OwnerAddress: owner, Status: domain.TokenRegistrationPending, WalletChallengeID: challenge.ID, CreatedAt: now, UpdatedAt: now}
	audit := domain.AdminAuditEntry{Action: "token_registration_submit", Actor: owner.Hex(), Target: reg.ID, Detail: reg.TokenID, CreatedAt: now.Format(time.RFC3339)}
	if _, err := store.db.ExecContext(ctx, `CREATE TRIGGER reject_iter46_audit BEFORE INSERT ON admin_audit_logs BEGIN SELECT RAISE(ABORT,'audit failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTokenRegistrationWithChallenge(ctx, reg, audit, now.Add(time.Minute)); err == nil {
		t.Fatal("expected rollback")
	}
	if _, err := store.GetWalletChallenge(ctx, challenge.ID, owner, now.Add(time.Minute)); err != nil {
		t.Fatalf("challenge consumed despite rollback: %v", err)
	}
	if _, err := store.GetTokenRegistration(ctx, reg.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("registration persisted: %v", err)
	}
	if _, err := store.db.ExecContext(ctx, `DROP TRIGGER reject_iter46_audit`); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTokenRegistrationWithChallenge(ctx, reg, audit, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.GetWalletChallenge(ctx, challenge.ID, owner, now.Add(time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("challenge replay allowed: %v", err)
	}
	reg.ID = "reg-iter46-replay"
	reg.TokenID = "iter46-replay"
	audit.Target = reg.ID
	if _, err := store.CreateTokenRegistrationWithChallenge(ctx, reg, audit, now.Add(time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("replay result: %v", err)
	}
	if _, err := store.GetTokenRegistration(ctx, reg.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("replay created registration: %v", err)
	}
}
