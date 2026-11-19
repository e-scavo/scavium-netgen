package sqlite

import (
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"
)

func TestActivationIdentity1044FailClosed(t *testing.T) {
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	signer := common.HexToAddress("0x1111111111111111111111111111111111111111")
	valid := chain.AuthorityEvidence{ChainID: 31337, Contract: contract, Signer: signer, Mechanism: "owner()"}
	if err := validateActivationIdentity1044(valid, 31337, contract, signer); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name             string
		mutate           func(*chain.AuthorityEvidence)
		chainID          int64
		contract, signer common.Address
	}{
		{name: "chain drift", mutate: func(e *chain.AuthorityEvidence) { e.ChainID = 1 }, chainID: 31337, contract: contract, signer: signer},
		{name: "contract drift", mutate: func(e *chain.AuthorityEvidence) { e.Contract = signer }, chainID: 31337, contract: contract, signer: signer},
		{name: "signer drift", mutate: func(e *chain.AuthorityEvidence) { e.Signer = contract }, chainID: 31337, contract: contract, signer: signer},
		{name: "missing mechanism", mutate: func(e *chain.AuthorityEvidence) { e.Mechanism = " " }, chainID: 31337, contract: contract, signer: signer},
		{name: "zero requested chain", mutate: func(e *chain.AuthorityEvidence) {}, chainID: 0, contract: contract, signer: signer},
		{name: "zero requested contract", mutate: func(e *chain.AuthorityEvidence) {}, chainID: 31337, signer: signer},
		{name: "zero requested signer", mutate: func(e *chain.AuthorityEvidence) {}, chainID: 31337, contract: contract},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := valid
			tc.mutate(&e)
			if err := validateActivationIdentity1044(e, tc.chainID, tc.contract, tc.signer); err == nil {
				t.Fatal("mismatched authority accepted")
			}
		})
	}
}
