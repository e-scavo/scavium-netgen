package config

import (
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestERC20DecimalsOutsideUint8Rejected1279(t *testing.T) {
	for _, decimals := range []int{-1, 256, 1000} {
		cfg := Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}
		cfg.Tokens = []TokenConfig{{ID: "erc", Symbol: "ERC", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: decimals, AmountWei: big.NewInt(1)}}
		if err := cfg.validateTokens(); err == nil || !strings.Contains(err.Error(), "decimals") {
			t.Fatalf("decimals %d: expected validation error, got %v", decimals, err)
		}
	}
	for _, decimals := range []int{0, 6, 255} {
		cfg := Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}
		cfg.Tokens = []TokenConfig{{ID: "erc", Symbol: "ERC", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: decimals, AmountWei: big.NewInt(1)}}
		if err := cfg.validateTokens(); err != nil {
			t.Fatalf("decimals %d: %v", decimals, err)
		}
	}
}

func TestERC20DecimalsJSONBoundary1280(t *testing.T) {
	for _, tc := range []struct {
		decimals int
		valid    bool
	}{{0, true}, {255, true}, {256, false}, {999, false}} {
		raw := fmt.Sprintf(`[{"id":"erc","symbol":"ERC","type":"erc20","address":"0x1111111111111111111111111111111111111111","decimals":%d,"amount_wei":"1"}]`, tc.decimals)
		tokens, err := parseTokensJSON(raw)
		if err != nil {
			t.Fatal(err)
		}
		cfg := Config{Symbol: "SCAV", AmountWei: big.NewInt(1), Tokens: tokens}
		err = cfg.validateTokens()
		if (err == nil) != tc.valid {
			t.Fatalf("decimals=%d valid=%v err=%v", tc.decimals, tc.valid, err)
		}
	}
}
