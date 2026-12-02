package httpapi

import (
	"context"
	"encoding/hex"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

type registrationExplicitSink5561 struct {
	committed []domain.FaucetTokenRegistration
}

func (s *registrationExplicitSink5561) CreatePendingTokenRegistration(_ context.Context, r domain.FaucetTokenRegistration) (domain.FaucetTokenRegistration, error) {
	panic("unsafe legacy write")
}
func (s *registrationExplicitSink5561) CreatePendingTokenRegistrationWithProof(_ context.Context, r domain.FaucetTokenRegistration, consume func() error) (domain.FaucetTokenRegistration, error) {
	if err := consume(); err != nil {
		return domain.FaucetTokenRegistration{}, err
	}
	s.committed = append(s.committed, r)
	return r, nil
}

func TestWalletRegistration5561ExplicitSinkNotReplacedByHandler(t *testing.T) {
	read := faucet.NewInMemoryReadService(configDefaults())
	explicit := &registrationExplicitSink5561{}
	read.SetTokenRegistrationSink(explicit)
	// The HTTP constructor may bind the default admin registry only if a
	// caller has not explicitly selected a registration registry already.
	_ = NewHandler(Dependencies{ReadService: read})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	c, err := read.CreateWalletChallenge(context.Background(), faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(c.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	req := faucet.TokenRegistrationRequest{TokenID: "explicit-5561", Symbol: "REG", Name: "Registration", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x3333333333333333333333333333333333333333"), OwnerAddress: owner, Decimals: 18, AmountWei: big.NewInt(100), WalletChallengeID: c.ID, WalletSignature: "0x" + hex.EncodeToString(sig)}
	if _, err = read.SubmitTokenRegistration(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if len(explicit.committed) != 1 || explicit.committed[0].TokenID != "explicit-5561" {
		t.Fatalf("explicit sink was overwritten: %+v", explicit.committed)
	}
}
