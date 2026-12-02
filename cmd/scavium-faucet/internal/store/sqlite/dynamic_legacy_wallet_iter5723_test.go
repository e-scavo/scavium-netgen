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

func TestIter5723LegacyWalletWriterCatalogEditRollsBackProofAndKey(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	addr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	tok := domain.FaucetTokenCatalogEntry{ID: "d5723", Symbol: "DYN", Name: "Dynamic", Type: domain.TokenTypeNative, AmountWei: big.NewInt(7), Enabled: true, Source: "admin"}
	if _, err := s.CreateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	proof := faucet.WalletChallenge{ID: "proof5723", Address: addr, Nonce: "n5723", Message: "message5723", CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, proof); err != nil {
		t.Fatal(err)
	}
	c := testClaim("d5723-claim")
	c.Address = addr
	c.TokenID = tok.ID
	c.TokenSymbol = tok.Symbol
	c.TokenType = tok.Type
	c.AmountWei = big.NewInt(7)
	day := now.Truncate(24 * time.Hour)
	write := func() (domain.Claim, string, error) {
		got, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, c, "idem5723", tok.ID, day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false, proof.ID, now)
		return got, reason, err
	}
	tok.Symbol = "NEW"
	if _, err := s.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if got, reason, err := write(); err == nil && reason == "" && got.ID != "" {
		t.Fatalf("stale wallet payment committed: %+v", got)
	}
	if _, err := s.GetWalletChallenge(ctx, proof.ID, addr, now); err != nil {
		t.Fatalf("proof consumed after reject: %v", err)
	}
	if _, err := s.GetClaimByIdempotencyKey(ctx, "idem5723"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("idempotency key consumed: %v", err)
	}
	tok.Symbol = "DYN"
	if _, err := s.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	got, reason, err := write()
	if err != nil || reason != "" || got.ID != c.ID {
		t.Fatalf("restored wallet writer: %+v %q %v", got, reason, err)
	}
	if _, err := s.GetWalletChallenge(ctx, proof.ID, addr, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("proof not consumed: %v", err)
	}
	tok.Symbol = "LATER"
	if _, err := s.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	replay, reason, err := write()
	if err != nil || reason != "" || replay.ID != c.ID {
		t.Fatalf("replay broken after catalog change: %+v %q %v", replay, reason, err)
	}
}
