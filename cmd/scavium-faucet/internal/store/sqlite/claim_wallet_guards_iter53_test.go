package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/common"
)

func TestWalletClaimWriterRejectsMissingChallengeIter53(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	claim := domain.Claim{ID: "iter53-empty", Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(1), Status: domain.ClaimStatusReceived, CreatedAt: now, UpdatedAt: now}
	day := now.Truncate(24 * time.Hour)
	for _, tc := range []struct {
		name, id string
		at       time.Time
	}{{"missing", "", now}, {"whitespace", "  ", now}, {"zero timestamp", "unused", time.Time{}}} {
		t.Run(tc.name, func(t *testing.T) {
			_, _, _, err := s.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, tc.id, tc.at)
			if !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("expected invalid challenge: %v", err)
			}
			if _, err := s.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("claim persisted: %v", err)
			}
		})
	}
}

func TestWalletClaimBudgetRejectionDoesNotConsumeChallengeIter53(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	ch := faucet.WalletChallenge{ID: "iter53-budget-ch", Address: owner, Nonce: "nonce", Message: "message", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	claim := domain.Claim{ID: "iter53-budget", Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(2), Status: domain.ClaimStatusReceived, CreatedAt: now, UpdatedAt: now}
	day := now.Truncate(24 * time.Hour)
	write := func(limit int64) (domain.Claim, string, error) {
		created, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, day, day.Add(24*time.Hour), big.NewInt(limit), "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, now.Add(time.Minute))
		return created, reason, err
	}
	if _, reason, err := write(1); err != nil || reason != "daily_budget_exceeded" {
		t.Fatalf("budget reject: %q %v", reason, err)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, owner, now.Add(time.Minute)); err != nil {
		t.Fatalf("budget consumed proof: %v", err)
	}
	if _, err := s.GetClaim(ctx, claim.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("budget inserted claim: %v", err)
	}
	if created, reason, err := write(3); err != nil || reason != "" || created.ID != claim.ID {
		t.Fatalf("retry: %+v %q %v", created, reason, err)
	}
	if _, err := s.GetWalletChallenge(ctx, ch.ID, owner, now.Add(time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("successful claim did not consume proof: %v", err)
	}
}

func TestWalletClaimConcurrentSingleUseIter53(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	ch := faucet.WalletChallenge{ID: "iter53-race-ch", Address: owner, Nonce: "nonce", Message: "message", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	day := now.Truncate(24 * time.Hour)
	const attempts = 2
	start := make(chan struct{})
	results := make(chan error, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			claim := domain.Claim{ID: fmt.Sprintf("iter53-race-%d", i), Address: owner, TokenID: "SCV", TokenSymbol: "SCV", AmountWei: big.NewInt(1), Status: domain.ClaimStatusReceived, CreatedAt: now, UpdatedAt: now}
			_, _, reason, err := s.CreateClaimWithWalletChallenge(ctx, claim, "", claim.TokenID, day, day.Add(24*time.Hour), nil, "", nil, []domain.ClaimStatus{domain.ClaimStatusReceived}, true, ch.ID, now.Add(time.Minute))
			if err == nil && reason != "" {
				err = fmt.Errorf("rejected: %s", reason)
			}
			results <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		} else if !errors.Is(err, domain.ErrWalletChallengeInvalid) {
			t.Logf("losing attempt: %v", err)
		}
	}
	if successes != 1 {
		t.Fatalf("expected one successful claim, got %d", successes)
	}
	persisted := 0
	for i := 0; i < attempts; i++ {
		_, err := s.GetClaim(ctx, fmt.Sprintf("iter53-race-%d", i))
		if err == nil {
			persisted++
		} else if !errors.Is(err, domain.ErrNotFound) {
			t.Fatal(err)
		}
	}
	if persisted != 1 {
		t.Fatalf("expected one persisted claim, got %d", persisted)
	}
}
