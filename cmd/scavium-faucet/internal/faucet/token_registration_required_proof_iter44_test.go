package faucet

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestTokenRegistrationRequiresWalletProofIter44(t *testing.T) {
	req := TokenRegistrationRequest{
		OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"),
		TokenID:      "test-token", Symbol: "TEST", Name: "Test Token", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x2222222222222222222222222222222222222222"),
		Decimals: 18, AmountWei: big.NewInt(1),
	}
	tests := []struct {
		name                 string
		challenge, signature string
	}{
		{name: "both absent"},
		{name: "challenge absent", signature: "0x1234"},
		{name: "signature absent", challenge: "challenge-1"},
		{name: "whitespace only", challenge: "  ", signature: "  "},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			candidate := req
			candidate.WalletChallengeID, candidate.WalletSignature = tc.challenge, tc.signature
			services := []struct {
				name   string
				submit func(context.Context, TokenRegistrationRequest) (domain.FaucetTokenRegistration, error)
			}{
				{"in-memory", NewInMemoryReadService(config.Config{}).SubmitTokenRegistration},
				{"persistent", NewPersistentReadService(config.Config{}, nil, nil, nil).SubmitTokenRegistration},
			}
			for _, svc := range services {
				t.Run(svc.name, func(t *testing.T) {
					_, err := svc.submit(context.Background(), candidate)
					if err == nil || !strings.Contains(err.Error(), "wallet_proof_incomplete") {
						t.Fatalf("expected missing wallet proof rejection, got %v", err)
					}
				})
			}
		})
	}
}
