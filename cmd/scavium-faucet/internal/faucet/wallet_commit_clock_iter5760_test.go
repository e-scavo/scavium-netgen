package faucet

import (
	"context"
	"encoding/hex"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestIter5760MemoryClaimCommitRechecksChallengeIssueTime(t *testing.T) {
	issued := time.Now().UTC().Truncate(time.Second)
	svc := NewInMemoryReadServiceWithClock(testConfig(), func() time.Time { return issued })
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	ch, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	req := ClaimRequest{Address: address, IdempotencyKey: "commit-clock-5760", WalletChallengeID: ch.ID, WalletSignature: "0x" + hex.EncodeToString(signature)}
	reads := 0
	svc.now = func() time.Time {
		reads++
		if reads >= 2 {
			return issued.Add(-time.Minute)
		}
		return issued.Add(time.Second)
	}
	if _, err := svc.CreateClaim(context.Background(), req); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("claim committed a proof before issuance: %v", err)
	}
	if len(svc.claimsByID) != 0 || len(svc.claimIDsByIdem) != 0 || svc.walletChallenges[ch.ID].ConsumedAt != nil {
		t.Fatal("premature commit mutated claim, idempotency or Wallet proof")
	}
	svc.now = func() time.Time { return issued.Add(2 * time.Second) }
	claim, err := svc.CreateClaim(context.Background(), req)
	if err != nil || claim.ID == "" {
		t.Fatalf("valid retry after clock recovery: %+v %v", claim, err)
	}
}

type registrationClockSink5761 struct{ writes int }

func (s *registrationClockSink5761) CreatePendingTokenRegistration(_ context.Context, reg domain.FaucetTokenRegistration) (domain.FaucetTokenRegistration, error) {
	s.writes++
	return reg, nil
}
func (s *registrationClockSink5761) CreatePendingTokenRegistrationWithProof(_ context.Context, reg domain.FaucetTokenRegistration, consume func() error) (domain.FaucetTokenRegistration, error) {
	if err := consume(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	s.writes++
	return reg, nil
}

func TestIter5761MemoryRegistrationCommitRechecksChallengeIssueTime(t *testing.T) {
	issued := time.Now().UTC().Truncate(time.Second)
	svc := NewInMemoryReadServiceWithClock(testConfig(), func() time.Time { return issued })
	sink := &registrationClockSink5761{}
	svc.SetTokenRegistrationSink(sink)
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	ch, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: address})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	req := TokenRegistrationRequest{OwnerAddress: address, TokenID: "register5761", Symbol: "REG", Name: "Registration 5761", Type: domain.TokenTypeERC20,
		Address: common.HexToAddress("0x3333333333333333333333333333333333333333"), Decimals: 18, AmountWei: big.NewInt(2), WalletChallengeID: ch.ID, WalletSignature: "0x" + hex.EncodeToString(sig)}
	calls := 0
	svc.now = func() time.Time {
		calls++
		if calls >= 4 {
			return issued.Add(-time.Minute)
		}
		return issued.Add(time.Second)
	}
	if _, err := svc.SubmitTokenRegistration(context.Background(), req); !errors.Is(err, ErrClaimRejected) {
		t.Fatalf("registration committed future-issued proof: %v", err)
	}
	if sink.writes != 0 || svc.walletChallenges[ch.ID].ConsumedAt != nil {
		t.Fatal("premature registration published or consumed proof")
	}
	svc.now = func() time.Time { return issued.Add(2 * time.Second) }
	reg, err := svc.SubmitTokenRegistration(context.Background(), req)
	if err != nil || reg.TokenID != req.TokenID || sink.writes != 1 {
		t.Fatalf("registration recovery %+v %v writes %d", reg, err, sink.writes)
	}
}
