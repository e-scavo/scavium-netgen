package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// The request may carry a timestamp from before the challenge expired.
// Even if that timestamp allows the initial consumption, it cannot authorize
// committing an auto-approved token after the challenge actually expired.
func TestVerifiedChallenge1019RejectsExpiredAtCommitAndRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	old := now.Add(-10 * time.Minute)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	challenge := faucet.WalletChallenge{ID: "wch-1019", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: old, ExpiresAt: old.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	reg := domain.FaucetTokenRegistration{ID: "reg-1019", TokenID: "token-1019", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, WalletChallengeID: challenge.ID}
	ev := chain.AuthorityEvidence{ChainID: 31337, Block: 50, BlockHash: common.HexToHash("0x1019"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	_, err := s.CreateVerifiedTokenRegistrationWithChallenge(ctx, reg, ev, old.Add(time.Minute))
	if !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("expired challenge should reject at commit: %v", err)
	}
	for _, table := range []string{"token_registrations", "faucet_tokens", "admin_audit_logs"} {
		var n int
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("rollback failed for %s: %d", table, n)
		}
	}
	var consumed any
	if err := s.db.QueryRowContext(ctx, "SELECT consumed_at FROM wallet_challenges WHERE id=?", challenge.ID).Scan(&consumed); err != nil {
		t.Fatal(err)
	}
	if consumed != nil {
		t.Fatalf("challenge consumed despite rollback: %v", consumed)
	}
}
