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

func TestIter5708DynamicCatalogCrossConnectionRecoveryAndReplay(t *testing.T) {
	a := openTempStore(t)
	defer a.Close()
	var path string
	if err := a.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	ctx := context.Background()
	tok := domain.FaucetTokenCatalogEntry{ID: "d5708", Symbol: "DYN", Name: "Dynamic", Type: domain.TokenTypeNative, AmountWei: big.NewInt(11), Enabled: true, Source: "admin"}
	if _, err := a.CreateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("d5708-claim")
	claim.TokenID = tok.ID
	claim.TokenSymbol = tok.Symbol
	claim.TokenType = tok.Type
	claim.AmountWei = big.NewInt(11)
	now := time.Now().UTC()
	start := now.Truncate(24 * time.Hour)
	write := func() (domain.Claim, string, error) {
		created, _, reason, err := b.CreateClaimWithCatalogBudgetAndCooldown(ctx, claim, "idem5708", tok.ID, start, start.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false, 0)
		return created, reason, err
	}
	tok.AmountWei = big.NewInt(12)
	if _, err := a.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if created, reason, err := write(); err == nil && reason == "" && created.ID != "" {
		t.Fatalf("cross-connection stale payout admitted: %+v", created)
	}
	if _, err := b.GetClaimByIdempotencyKey(ctx, "idem5708"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rejected claim reserved key: %v", err)
	}
	tok.AmountWei = big.NewInt(11)
	if _, err := a.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	created, reason, err := write()
	if err != nil || reason != "" || created.ID != claim.ID {
		t.Fatalf("recovery after catalog restored: %+v %q %v", created, reason, err)
	}
	// A committed claim is immutable and must be recoverable even after a later
	// legitimate catalog edit; it is not a request for a second payout.
	tok.AmountWei = big.NewInt(13)
	if _, err := a.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	replay, reason, err := write()
	if err != nil || reason != "" || replay.ID != created.ID {
		t.Fatalf("idempotent replay broken by catalog edit: %+v %q %v", replay, reason, err)
	}
}

func TestIter5709StaleDynamicSnapshotCannotConsumeWalletChallenge(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	tok := domain.FaucetTokenCatalogEntry{ID: "d5709", Symbol: "DYN", Name: "Dynamic", Type: domain.TokenTypeNative, AmountWei: big.NewInt(7), Enabled: true, Source: "admin"}
	if _, err := s.CreateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	addr := common.HexToAddress("0x1111111111111111111111111111111111111111")
	proof := faucet.WalletChallenge{ID: "proof5709", Address: addr, Nonce: "n5709", Message: "signed 5709", CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, proof); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("d5709-claim")
	claim.Address = addr
	claim.TokenID = tok.ID
	claim.TokenSymbol = tok.Symbol
	claim.TokenType = tok.Type
	claim.AmountWei = big.NewInt(7)
	day := now.Truncate(24 * time.Hour)
	write := func() (domain.Claim, string, error) {
		created, _, reason, err := s.CreateClaimWithWalletChallengeAndCooldown(ctx, claim, "idem5709", tok.ID, day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false, proof.ID, now, 0)
		return created, reason, err
	}
	tok.AmountWei = big.NewInt(8)
	if _, err := s.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if created, reason, err := write(); err == nil && reason == "" && created.ID != "" {
		t.Fatalf("stale wallet payout admitted: %+v", created)
	}
	if _, err := s.GetWalletChallenge(ctx, proof.ID, addr, now); err != nil {
		t.Fatalf("denial consumed proof: %v", err)
	}
	if _, err := s.GetClaimByIdempotencyKey(ctx, "idem5709"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("denial reserved key: %v", err)
	}
	tok.AmountWei = big.NewInt(7)
	if _, err := s.UpdateFaucetToken(ctx, tok); err != nil {
		t.Fatal(err)
	}
	created, reason, err := write()
	if err != nil || reason != "" || created.ID != claim.ID {
		t.Fatalf("valid wallet claim after restore: %+v %q %v", created, reason, err)
	}
	if _, err := s.GetWalletChallenge(ctx, proof.ID, addr, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("confirmed proof not consumed: %v", err)
	}
}
