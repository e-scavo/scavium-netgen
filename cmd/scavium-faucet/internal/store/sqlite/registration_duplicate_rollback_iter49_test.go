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

// A duplicate pending registration must not consume a second, valid proof.
func TestDuplicatePendingRegistrationDoesNotConsumeChallengeIter49(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	makeChallenge := func(id string) {
		t.Helper()
		_, err := s.CreateWalletChallenge(ctx, faucet.WalletChallenge{ID: id, Address: owner, Nonce: id, Message: "signed", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)})
		if err != nil {
			t.Fatal(err)
		}
	}
	makeReg := func(id, challenge string) domain.FaucetTokenRegistration {
		return domain.FaucetTokenRegistration{ID: id, TokenID: "same-token-iter49", Symbol: "TST", Name: "Test", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(1), OwnerAddress: owner, Status: domain.TokenRegistrationPending, WalletChallengeID: challenge, CreatedAt: now, UpdatedAt: now}
	}
	makeAudit := func(id string) domain.AdminAuditEntry {
		return domain.AdminAuditEntry{Action: "token_registration_submit", Actor: owner.Hex(), Target: id, Detail: "same-token-iter49", CreatedAt: now.Format(time.RFC3339)}
	}
	makeChallenge("iter49-first")
	if _, err := s.CreateTokenRegistrationWithChallenge(ctx, makeReg("reg49-first", "iter49-first"), makeAudit("reg49-first"), now); err != nil {
		t.Fatal(err)
	}
	makeChallenge("iter49-second")
	if _, err := s.CreateTokenRegistrationWithChallenge(ctx, makeReg("reg49-second", "iter49-second"), makeAudit("reg49-second"), now); err == nil {
		t.Fatal("duplicate pending registration accepted")
	}
	if _, err := s.GetWalletChallenge(ctx, "iter49-second", owner, now); err != nil {
		t.Fatalf("duplicate consumed unrelated challenge: %v", err)
	}
	if _, err := s.GetTokenRegistration(ctx, "reg49-second"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("duplicate persisted: %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, "iter49-first", owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("successful registration did not consume challenge: %v", err)
	}
}
