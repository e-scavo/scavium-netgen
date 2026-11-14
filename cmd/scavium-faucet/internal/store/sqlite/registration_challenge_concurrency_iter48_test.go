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

// Concurrent submissions must never create two registrations from one proof.
func TestRegistrationChallengeConcurrentSingleUseIter48(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	challenge := faucet.WalletChallenge{ID: "wch-iter48-race", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	const attempts = 2
	start := make(chan struct{})
	results := make(chan error, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			id := fmt.Sprintf("iter48-reg-%d", i)
			reg := domain.FaucetTokenRegistration{ID: id, TokenID: fmt.Sprintf("iter48-token-%d", i), Symbol: "TEST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), Decimals: 18, AmountWei: big.NewInt(1), OwnerAddress: owner, Status: domain.TokenRegistrationPending, WalletChallengeID: challenge.ID, CreatedAt: now, UpdatedAt: now}
			audit := domain.AdminAuditEntry{Action: "token_registration_submit", Actor: owner.Hex(), Target: id, Detail: reg.TokenID, CreatedAt: now.Format(time.RFC3339)}
			_, err := s.CreateTokenRegistrationWithChallenge(ctx, reg, audit, now.Add(time.Minute))
			results <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if !errors.Is(err, domain.ErrWalletChallengeInvalid) {
			t.Logf("concurrent losing attempt returned: %v", err)
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly one successful registration, got %d", success)
	}
	count := 0
	for i := 0; i < attempts; i++ {
		_, err := s.GetTokenRegistration(ctx, fmt.Sprintf("iter48-reg-%d", i))
		if err == nil {
			count++
		} else if !errors.Is(err, domain.ErrNotFound) {
			t.Fatal(err)
		}
	}
	if count != 1 {
		t.Fatalf("expected exactly one persisted registration, got %d", count)
	}
	if _, err := s.GetWalletChallenge(ctx, challenge.ID, owner, now.Add(time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("challenge remains usable: %v", err)
	}
}

// Invalid owner or expiry must never consume a legitimate registration challenge.
func TestRegistrationChallengeOwnerAndExpiryIter48(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	challenge := faucet.WalletChallenge{ID: "wch-iter48-owner", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now, ExpiresAt: now.Add(time.Minute)}
	if _, err := s.CreateWalletChallenge(ctx, challenge); err != nil {
		t.Fatal(err)
	}
	reg := domain.FaucetTokenRegistration{ID: "iter48-owner-reg", TokenID: "iter48-owner-token", Symbol: "TEST", Name: "Test", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x2222222222222222222222222222222222222222"), Decimals: 18, AmountWei: big.NewInt(1), OwnerAddress: other, Status: domain.TokenRegistrationPending, WalletChallengeID: challenge.ID, CreatedAt: now, UpdatedAt: now}
	audit := domain.AdminAuditEntry{Action: "token_registration_submit", Actor: other.Hex(), Target: reg.ID, Detail: reg.TokenID, CreatedAt: now.Format(time.RFC3339)}
	if _, err := s.CreateTokenRegistrationWithChallenge(ctx, reg, audit, now); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("wrong owner: %v", err)
	}
	if _, err := s.GetWalletChallenge(ctx, challenge.ID, owner, now); err != nil {
		t.Fatalf("wrong owner consumed challenge: %v", err)
	}
	reg.OwnerAddress = owner
	if _, err := s.CreateTokenRegistrationWithChallenge(ctx, reg, audit, now.Add(2*time.Minute)); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("expired challenge: %v", err)
	}
	if _, err := s.GetTokenRegistration(ctx, reg.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("invalid attempt persisted: %v", err)
	}
}
