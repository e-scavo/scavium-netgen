package faucet

import (
	"context"
	"math/big"
	"strconv"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Both backends must reject impossible ERC20 precision before touching a wallet challenge.
func TestTokenRegistrationRejectsUnsupportedDecimalsIter45(t *testing.T) {
	for _, decimals := range []int{-1, 37, 255} {
		req := TokenRegistrationRequest{
			TokenID: "precision-test", Symbol: "PREC", Name: "Precision", Type: domain.TokenTypeERC20,
			Address:      common.HexToAddress("0x2222222222222222222222222222222222222222"),
			OwnerAddress: common.HexToAddress("0x1111111111111111111111111111111111111111"),
			Decimals:     decimals, AmountWei: big.NewInt(1),
			WalletChallengeID: "unconsumed", WalletSignature: "0x1234",
		}
		for _, svc := range []struct {
			name   string
			submit func(context.Context, TokenRegistrationRequest) (domain.FaucetTokenRegistration, error)
		}{
			{"memory", NewInMemoryReadService(config.Config{}).SubmitTokenRegistration},
			{"persistent", NewPersistentReadService(config.Config{}, nil, nil, nil).SubmitTokenRegistration},
		} {
			t.Run(svc.name+"/"+strconv.Itoa(decimals), func(t *testing.T) {
				_, err := svc.submit(context.Background(), req)
				if err == nil || !strings.Contains(err.Error(), "invalid_token_registration") {
					t.Fatalf("decimals=%d: expected invalid_token_registration, got %v", decimals, err)
				}
			})
		}
	}
}
