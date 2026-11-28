package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A wallet-proof writer must not create a claim or reserve budget when its
// proof reference or verification time is missing, even if a replay key exists.
func TestClaim3666WalletWriterRejectsMissingProofWithoutSideEffects(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	for _, tc := range []struct {
		name, challenge string
		at              time.Time
	}{
		{"empty-challenge", "", now},
		{"spaces-challenge", "  ", now},
		{"missing-time", "challenge-3666", time.Time{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			claim := testClaim("wallet-3666-" + tc.name)
			claim.TokenID = "native"
			claim.AmountWei = big.NewInt(4)
			claim.CreatedAt, claim.UpdatedAt = now, now
			_, _, _, err := s.CreateClaimWithWalletChallenge(ctx, claim, "wallet-key-3666-"+tc.name, "native", start, end, big.NewInt(5), "", nil, statuses, true, tc.challenge, tc.at)
			if !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("expected wallet proof error, got %v", err)
			}
			if _, err := s.GetClaim(ctx, claim.ID); err == nil {
				t.Fatal("invalid wallet claim persisted")
			}
			used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
			if err != nil || used.Cmp(big.NewInt(0)) != 0 {
				t.Fatalf("budget changed: %v, %v", used, err)
			}
		})
	}
}

// A retry key belonging to an existing proofless claim must not allow the
// proof-bearing writer to bypass its mandatory challenge validation.
func TestClaim3667WalletWriterCannotReplayWithoutProof(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	start, end := now.Add(-time.Hour), now.Add(time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusQueued}
	c := testClaim("wallet-3667-original")
	c.TokenID = "native"
	c.AmountWei = big.NewInt(4)
	c.CreatedAt, c.UpdatedAt = now, now
	saved, _, reason, err := s.CreateClaimWithIdempotencyAndBudgets(ctx, c, "wallet-3667-key", "native", start, end, big.NewInt(5), "", nil, statuses)
	if err != nil || reason != "" {
		t.Fatalf("setup: %v %q", err, reason)
	}
	retry := c
	retry.ID = "wallet-3667-retry"
	_, _, _, err = s.CreateClaimWithWalletChallenge(ctx, retry, "wallet-3667-key", "native", start, end, big.NewInt(5), "", nil, statuses, true, "", now)
	if !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("proofless replay accepted: %v", err)
	}
	got, err := s.GetClaimByIdempotencyKey(ctx, "wallet-3667-key")
	if err != nil || got.ID != saved.ID {
		t.Fatalf("original replay identity changed: %v %v", got.ID, err)
	}
	if _, err := s.GetClaim(ctx, retry.ID); err == nil {
		t.Fatal("retry persisted")
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "native", start, end, statuses)
	if err != nil || used.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("usage %v: %v", used, err)
	}
}
