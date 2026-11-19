package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

func TestClaimChallenge1020ExpiredAtCommitRollsBack(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	actual := time.Now().UTC().Truncate(time.Second)
	old := actual.Add(-10 * time.Minute)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	ch := faucet.WalletChallenge{ID: "claim-challenge-1020", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: old, ExpiresAt: old.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	claim := domain.Claim{ID: "claim-1020", Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(1), Status: domain.ClaimStatusReceived, CreatedAt: actual, UpdatedAt: actual}
	_, _, _, err := s.CreateClaimWithWalletChallenge(ctx, claim, "idem-1020", claim.TokenID, actual.Truncate(24*time.Hour), actual.Truncate(24*time.Hour).Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, old.Add(time.Minute))
	if !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("expired challenge accepted: %v", err)
	}
	if _, err := s.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("claim persisted: %v", err)
	}
	var consumed any
	if err := s.db.QueryRowContext(ctx, "SELECT consumed_at FROM wallet_challenges WHERE id=?", ch.ID).Scan(&consumed); err != nil {
		t.Fatal(err)
	}
	if consumed != nil {
		t.Fatalf("challenge consumed after rollback: %v", consumed)
	}
}
