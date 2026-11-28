package sqlite

import (
	"context"
	"errors"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// A verified wallet challenge is single-use even when two distinct approvals
// compete for it. The loser must not consume daily budget or persist a claim.
func TestClaim3669ConcurrentWalletChallengeSingleUse(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	ch := faucet.WalletChallenge{ID: "wallet-3669", Address: owner, Nonce: "nonce-3669", Message: "signed-3669", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	type result struct {
		id, reason string
		err        error
	}
	out := make(chan result, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, id := range []string{"wallet-3669-a", "wallet-3669-b"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			<-start
			claim := domain.Claim{ID: id, Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(4), Status: domain.ClaimStatusReceived, CreatedAt: now, UpdatedAt: now}
			got, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, now.Truncate(24*time.Hour), now.Truncate(24*time.Hour).Add(24*time.Hour), big.NewInt(10), "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, now)
			out <- result{id: got.ID, reason: reason, err: err}
		}(id)
	}
	close(start)
	wg.Wait()
	close(out)
	successes, invalid := 0, 0
	for r := range out {
		switch {
		case r.err == nil && r.reason == "" && r.id != "":
			successes++
		case errors.Is(r.err, domain.ErrWalletChallengeInvalid):
			invalid++
		default:
			t.Fatalf("unexpected competing result: %+v", r)
		}
	}
	if successes != 1 || invalid != 1 {
		t.Fatalf("successes=%d invalid=%d", successes, invalid)
	}
	used, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", now.Truncate(24*time.Hour), now.Truncate(24*time.Hour).Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil || used.Cmp(big.NewInt(4)) != 0 {
		t.Fatalf("budget=%v err=%v", used, err)
	}
}

// A rejected wallet approval must leave its proof available for a valid retry.
func TestClaim3670WalletBudgetRejectPreservesChallenge(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	ch := faucet.WalletChallenge{ID: "wallet-3670", Address: owner, Nonce: "nonce-3670", Message: "signed-3670", CreatedAt: now.Add(-time.Minute), ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	claim := domain.Claim{ID: "wallet-3670-claim", Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(4), Status: domain.ClaimStatusReceived, CreatedAt: now, UpdatedAt: now}
	day := now.Truncate(24 * time.Hour)
	statuses := []domain.ClaimStatus{domain.ClaimStatusReceived}
	_, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "wallet-3670-key", claim.TokenID, day, day.Add(24*time.Hour), big.NewInt(3), "", nil, statuses, true, ch.ID, now)
	if err != nil || reason != "daily_budget_exceeded" {
		t.Fatalf("expected budget rejection: %q %v", reason, err)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, owner, now); err != nil {
		t.Fatalf("proof consumed on budget rejection: %v", err)
	}
	got, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "wallet-3670-key", claim.TokenID, day, day.Add(24*time.Hour), big.NewInt(5), "", nil, statuses, true, ch.ID, now)
	if err != nil || reason != "" || got.ID != claim.ID {
		t.Fatalf("retry: %+v %q %v", got, reason, err)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, owner, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("proof not consumed on success: %v", err)
	}
}
