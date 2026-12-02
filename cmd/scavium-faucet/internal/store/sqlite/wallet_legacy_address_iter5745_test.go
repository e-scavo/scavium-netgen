package sqlite

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Wallet challenges written by older clients can store a valid EVM address
// in lowercase. Get/Consume accept this encoding; the atomic payout and
// registration paths must identify that same address without requiring an
// identical EIP-55 text representation.
func TestIter5745LegacyWalletChallengeAddressMatchesAtomicClaim(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	address := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	ch := domain.WalletChallenge{ID: "w5745", Address: address, Nonce: "n5745", Message: "signed5745", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(10 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE wallet_challenges SET address=? WHERE id=?`, strings.ToLower(address.Hex()), ch.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, address, now); err != nil {
		t.Fatalf("valid legacy challenge unreadable: %v", err)
	}
	claim := testClaim("claim5745")
	claim.Address = address
	claim.TokenID = "native"
	claim.TokenSymbol = "SCAV"
	claim.TokenType = domain.TokenTypeNative
	claim.AmountWei = big.NewInt(2)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	day := now.Truncate(24 * time.Hour)
	got, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "idem5745", "native", day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, ch.ID, now)
	if err != nil || reason != "" || got.ID != claim.ID {
		t.Fatalf("atomic legacy claim rejected: got=%+v reason=%q err=%v", got, reason, err)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, address, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("proof not consumed exactly once: %v", err)
	}
	replay, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "idem5745", "native", day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, ch.ID, now)
	if err != nil || reason != "" || replay.ID != got.ID {
		t.Fatalf("idempotent replay failed: %v, %q, %+v", err, reason, replay)
	}
}

func TestIter5746LegacyWalletChallengeAddressMatchesAtomicRegistration(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	address := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	ch := domain.WalletChallenge{ID: "reg5746", Address: address, Nonce: "n5746", Message: "signed5746", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(10 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE wallet_challenges SET address=? WHERE id=?`, strings.ToLower(address.Hex()), ch.ID); err != nil {
		t.Fatal(err)
	}
	reg := domain.FaucetTokenRegistration{OwnerAddress: address, WalletChallengeID: ch.ID}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := consumeRegistrationChallengeTx(ctx, tx, reg, now); err != nil {
		t.Fatalf("atomic registration proof rejected: %v", err)
	}
	if err := validateConsumedChallengeAtCommit1019(ctx, tx, reg); err != nil {
		t.Fatalf("consumed proof rejected at commit: %v", err)
	}
	// Rollback the fixture transaction; the challenge must remain available.
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, address, now); err != nil {
		t.Fatalf("rolled back proof was consumed: %v", err)
	}
	wrong := common.HexToAddress("0x1111111111111111111111111111111111111111")
	reg.OwnerAddress = wrong
	tx2, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx2.Rollback()
	if err := consumeRegistrationChallengeTx(ctx, tx2, reg, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("other wallet accepted legacy proof: %v", err)
	}
}
