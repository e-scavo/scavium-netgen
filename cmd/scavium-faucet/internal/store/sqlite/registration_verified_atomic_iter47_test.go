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

// A failed auto-approval must not consume the proof or persist any of the
// registration, disabled catalog token, and audit side effects.
func TestVerifiedRegistrationChallengeRollbackAndReplayIter47(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	challenge := faucet.WalletChallenge{ID: "wch-iter47", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	reg := domain.FaucetTokenRegistration{ID: "reg-iter47", TokenID: "token-iter47", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, WalletChallengeID: challenge.ID, CreatedAt: now, UpdatedAt: now}
	ev := chain.AuthorityEvidence{ChainID: 31337, Block: 50, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_iter47_audit BEFORE INSERT ON admin_audit_logs BEGIN SELECT RAISE(ABORT,'audit failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateVerifiedTokenRegistrationWithChallenge(ctx, reg, ev, now); err == nil {
		t.Fatal("expected failed audit")
	}
	if _, err := s.GetWalletChallenge(ctx, challenge.ID, owner, now); err != nil {
		t.Fatalf("proof consumed on rollback: %v", err)
	}
	if _, err := s.GetTokenRegistration(ctx, reg.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("registration persisted: %v", err)
	}
	if _, err := s.GetFaucetToken(ctx, reg.TokenID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("catalog token persisted: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_iter47_audit`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateVerifiedTokenRegistrationWithChallenge(ctx, reg, ev, now); err != nil {
		t.Fatalf("retry after rollback: %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, challenge.ID, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("proof not consumed: %v", err)
	}
	reg.ID = "reg-iter47-replay"
	reg.TokenID = "token-iter47-replay"
	if _, err := s.CreateVerifiedTokenRegistrationWithChallenge(ctx, reg, ev, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("replay: %v", err)
	}
	if _, err := s.GetTokenRegistration(ctx, reg.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("replay persisted: %v", err)
	}
}
