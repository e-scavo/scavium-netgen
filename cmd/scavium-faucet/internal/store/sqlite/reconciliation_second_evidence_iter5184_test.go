package sqlite

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"
)

func TestRecheckedTerminalEvidence5184(t *testing.T) {
	good := chain.SignedAttemptInspection{Hash: common.HexToHash("0x11"), BlockHash: common.HexToHash("0x22"), ReceiptEvidenceHash: common.HexToHash("0x33"), ReceiptFound: true, Confirmed: true, ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 3, BlockNumber: 100, GasUsed: 21000}
	if !validRecheckedTerminalEvidence5184(good, good, 3) {
		t.Fatal("valid receipt rejected")
	}
	for _, tc := range []struct {
		name   string
		change func(*chain.SignedAttemptInspection)
	}{
		{"confirmations-overflow", func(v *chain.SignedAttemptInspection) { v.Confirmations = math.MaxInt64 + 1 }},
		{"confirmations-regressed", func(v *chain.SignedAttemptInspection) { v.Confirmations = 2 }},
		{"block-zero", func(v *chain.SignedAttemptInspection) { v.BlockNumber = 0 }},
		{"block-overflow", func(v *chain.SignedAttemptInspection) { v.BlockNumber = math.MaxInt64 + 1 }},
		{"gas-low", func(v *chain.SignedAttemptInspection) { v.GasUsed = 20999 }},
		{"gas-overflow", func(v *chain.SignedAttemptInspection) { v.GasUsed = math.MaxInt64 + 1 }},
		{"receipt-hash-drift", func(v *chain.SignedAttemptInspection) { v.ReceiptEvidenceHash = common.HexToHash("0x44") }},
		{"block-hash-drift", func(v *chain.SignedAttemptInspection) { v.BlockHash = common.HexToHash("0x44") }},
		{"reverted", func(v *chain.SignedAttemptInspection) { v.Reverted = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changed := good
			tc.change(&changed)
			if validRecheckedTerminalEvidence5184(good, changed, 3) {
				t.Fatal("unsafe second receipt accepted")
			}
		})
	}
}
