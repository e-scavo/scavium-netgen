package faucet

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type registrationSink5558 struct {
	calls     int
	fail      error
	cancel    context.CancelFunc
	committed []domain.FaucetTokenRegistration
}

func (s *registrationSink5558) CreatePendingTokenRegistration(ctx context.Context, reg domain.FaucetTokenRegistration) (domain.FaucetTokenRegistration, error) {
	return domain.FaucetTokenRegistration{}, errors.New("legacy method must not be used")
}
func (s *registrationSink5558) CreatePendingTokenRegistrationWithProof(ctx context.Context, reg domain.FaucetTokenRegistration, consume func() error) (domain.FaucetTokenRegistration, error) {
	s.calls++
	if s.cancel != nil {
		s.cancel()
	}
	if s.fail != nil {
		return domain.FaucetTokenRegistration{}, s.fail
	}
	if err := ctx.Err(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	if err := consume(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	s.committed = append(s.committed, reg)
	return reg, nil
}
func registrationSigned5558(t *testing.T, svc *InMemoryReadService) (TokenRegistrationRequest, common.Address) {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	challenge, err := svc.CreateWalletChallenge(context.Background(), WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	return TokenRegistrationRequest{TokenID: "registration-5558", Symbol: "REG", Name: "Registration", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x3333333333333333333333333333333333333333"), OwnerAddress: owner, Decimals: 18, AmountWei: big.NewInt(100), WalletChallengeID: challenge.ID, WalletSignature: "0x" + common.Bytes2Hex(signature)}, owner
}

func TestRegistration5558SinkFailureAndCancellationPreserveProof(t *testing.T) {
	for _, tc := range []string{"sink-reject", "cancel-before-commit"} {
		t.Run(tc, func(t *testing.T) {
			svc := NewInMemoryReadService(config.Config{})
			req, _ := registrationSigned5558(t, svc)
			sink := &registrationSink5558{}
			ctx := context.Background()
			if tc == "sink-reject" {
				sink.fail = errors.New("injected sink error")
			} else {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				defer cancel()
				sink.cancel = cancel
			}
			svc.SetTokenRegistrationSink(sink)
			if _, err := svc.SubmitTokenRegistration(ctx, req); err == nil {
				t.Fatal("expected sink/cancel failure")
			}
			if len(sink.committed) != 0 {
				t.Fatal("commit on rejected request")
			}
			if svc.walletChallenges[req.WalletChallengeID].ConsumedAt != nil {
				t.Fatal("proof consumed before failed sink commit")
			}
			sink.fail = nil
			sink.cancel = nil
			if _, err := svc.SubmitTokenRegistration(context.Background(), req); err != nil {
				t.Fatalf("signed retry: %v", err)
			}
			if len(sink.committed) != 1 {
				t.Fatalf("successful commits=%d", len(sink.committed))
			}
			if _, err := svc.SubmitTokenRegistration(context.Background(), req); !errors.Is(err, ErrClaimRejected) {
				t.Fatalf("replay=%v", err)
			}
		})
	}
}

type registrationLegacySink5558 struct{}

func (*registrationLegacySink5558) CreatePendingTokenRegistration(_ context.Context, r domain.FaucetTokenRegistration) (domain.FaucetTokenRegistration, error) {
	return r, nil
}
func TestRegistration5558LegacySinkFailsClosedWithoutBurningProof(t *testing.T) {
	svc := NewInMemoryReadService(config.Config{})
	req, _ := registrationSigned5558(t, svc)
	svc.SetTokenRegistrationSink(&registrationLegacySink5558{})
	if _, err := svc.SubmitTokenRegistration(context.Background(), req); err == nil {
		t.Fatal("legacy sink accepted unsafe proof consumption")
	}
	if svc.walletChallenges[req.WalletChallengeID].ConsumedAt != nil {
		t.Fatal("legacy sink burned proof")
	}
	sink := &registrationSink5558{}
	svc.SetTokenRegistrationSink(sink)
	if _, err := svc.SubmitTokenRegistration(context.Background(), req); err != nil {
		t.Fatalf("same proof after installing safe sink: %v", err)
	}
	if len(sink.committed) != 1 {
		t.Fatal("safe retry did not commit")
	}
}
