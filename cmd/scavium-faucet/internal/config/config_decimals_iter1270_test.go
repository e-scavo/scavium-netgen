package config

import (
	"github.com/ethereum/go-ethereum/common"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestERC20ZeroDecimalsPreserved1270(t *testing.T) {
	cfg := Config{Symbol: "SCAV", AmountWei: big.NewInt(1), Tokens: []TokenConfig{{ID: "zero", Symbol: "ZERO", Type: domain.TokenTypeERC20, Address: common.HexToAddress("0x1111111111111111111111111111111111111111"), Decimals: 0, AmountWei: big.NewInt(1)}}}
	got, ok := cfg.TokenByID("zero")
	if !ok || got.Decimals != 0 {
		t.Fatalf("ERC20 zero decimals must be preserved, got %+v ok=%v", got, ok)
	}
}

func TestUnknownDefaultTokenRejected1271(t *testing.T) {
	cfg := Config{Symbol: "SCAV", AmountWei: big.NewInt(1), DefaultTokenID: "missing", Tokens: []TokenConfig{{ID: "actual", Symbol: "ACT", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(1)}}}
	if err := cfg.validateTokens(); err == nil {
		t.Fatal("unknown default token must not silently fall back to first token")
	}
}

func TestERC20ZeroDecimalsFromJSON1272(t *testing.T) {
	tokens, err := parseTokensJSON(`[{"id":"zero","symbol":"ZERO","type":"erc20","address":"0x1111111111111111111111111111111111111111","decimals":0,"amount_wei":"1"}]`)
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{Symbol: "SCAV", AmountWei: big.NewInt(1), Tokens: tokens}
	if got := cfg.NormalizedTokens()[0].Decimals; got != 0 {
		t.Fatalf("zero-decimal ERC20 JSON changed to %d", got)
	}
}

func TestLegacyNativeDecimalsRemainEighteen1272(t *testing.T) {
	cfg := Config{Symbol: "SCAV", AmountWei: big.NewInt(1)}
	if got := cfg.DefaultToken().Decimals; got != 18 {
		t.Fatalf("legacy native decimals = %d", got)
	}
}
