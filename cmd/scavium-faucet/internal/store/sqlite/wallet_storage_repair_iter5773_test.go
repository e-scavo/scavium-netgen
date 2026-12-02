package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A corrupt durable proof must not reserve idempotency or consume the proof.
// Once the canonical TEXT evidence is restored, the same request succeeds
// exactly once and its idempotent replay still works.
func TestIter5773WalletStorageRejectionThenRepairPreservesAtomicReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	address := common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7")
	ch := domain.WalletChallenge{ID: "w5773", Address: address, Nonce: "n5773", Message: "signed5773", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(10 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE wallet_challenges SET nonce=CAST(nonce AS BLOB) WHERE id=?`, ch.ID); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("claim5773")
	claim.Address = address
	claim.TokenID = "native"
	claim.TokenSymbol = "SCAV"
	claim.TokenType = domain.TokenTypeNative
	claim.AmountWei = big.NewInt(2)
	claim.CreatedAt = now
	claim.UpdatedAt = now
	day := now.Truncate(24 * time.Hour)
	write := func(key string, c domain.Claim) (domain.Claim, string, error) {
		got, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, c, key, "native", day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, true, ch.ID, now)
		return got, reason, err
	}
	if _, reason, err := write("idem5773", claim); reason != "invalid_wallet_challenge" && !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("corrupt nonce authorized payout: reason=%q err=%v", reason, err)
	}
	if _, err := s.GetClaimByIdempotencyKey(ctx, "idem5773"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("failed claim reserved idempotency: %v", err)
	}
	var consumed any
	if err := s.db.QueryRowContext(ctx, `SELECT consumed_at FROM wallet_challenges WHERE id=?`, ch.ID).Scan(&consumed); err != nil || consumed != nil {
		t.Fatalf("failed claim consumed proof: %v %v", consumed, err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE wallet_challenges SET nonce=CAST(nonce AS TEXT) WHERE id=?`, ch.ID); err != nil {
		t.Fatal(err)
	}
	first, reason, err := write("idem5773", claim)
	if err != nil || reason != "" || first.ID != claim.ID {
		t.Fatalf("repair did not enable payout: %+v %q %v", first, reason, err)
	}
	replay, reason, err := write("idem5773", claim)
	if err != nil || reason != "" || replay.ID != first.ID {
		t.Fatalf("idempotent replay broken: %+v %q %v", replay, reason, err)
	}
	other := claim
	other.ID = "other5773"
	if _, reason, err := write("idem-new5773", other); err == nil && reason == "" {
		t.Fatal("consumed proof authorized second payout")
	}
	if _, err := s.GetClaimByIdempotencyKey(ctx, "idem-new5773"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second payout reserved idempotency: %v", err)
	}
}
