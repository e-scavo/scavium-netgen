package sqlite

import (
	"math"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestFencedBatchTerminalPreflight5208(t *testing.T) {
	good := &SendingRPCInspection{}
	good.Chain.ReceiptFound = true
	good.Chain.Confirmed = true
	good.Chain.ReceiptStatus = 1
	good.Chain.Confirmations = 3
	good.Chain.BlockHash = common.HexToHash("0x01")
	good.Chain.BlockNumber = 100
	good.Chain.GasUsed = 21000
	good.Chain.ReceiptEvidenceHash = common.HexToHash("0x02")
	if err := validateFencedBatchTerminalPreflight5208(good, 3); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		mutate func(*SendingRPCInspection)
	}{
		{"intrinsic gas", func(r *SendingRPCInspection) { r.Chain.GasUsed = 20999 }},
		{"overflow confirmations", func(r *SendingRPCInspection) { r.Chain.Confirmations = math.MaxUint64 }},
		{"missing fingerprint", func(r *SendingRPCInspection) { r.Chain.ReceiptEvidenceHash = common.Hash{} }},
		{"failed unclassified", func(r *SendingRPCInspection) { r.Chain.ReceiptStatus = 0; r.Chain.Confirmed = false }},
		{"unknown receipt status", func(r *SendingRPCInspection) { r.Chain.ReceiptStatus = 2; r.Chain.Confirmed = false }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := *good
			tc.mutate(&r)
			if err := validateFencedBatchTerminalPreflight5208(&r, 3); err == nil {
				t.Fatal("accepted invalid receipt")
			}
		})
	}
	pending := *good
	pending.Chain.ReceiptFound = false
	pending.Chain.Confirmed = false
	if err := validateFencedBatchTerminalPreflight5208(&pending, 3); err != nil {
		t.Fatal(err)
	}
	reverted := *good
	reverted.Chain.Confirmed = false
	reverted.Chain.Reverted = true
	reverted.Chain.ReceiptStatus = 0
	if err := validateFencedBatchTerminalPreflight5208(&reverted, 3); err != nil {
		t.Fatal(err)
	}
}

// Iter5221: all receipt states pass through the same bounded durable RPC
// observation contract; pending and reverted receipts cannot bypass the
// confirmation-depth range check simply because no payout will be committed.
func TestFencedBatchNonterminalEvidenceRange5221(t *testing.T) {
	for _, state := range []string{"pending", "immature", "reverted"} {
		t.Run(state, func(t *testing.T) {
			r := &SendingRPCInspection{}
			r.Chain.Confirmations = math.MaxUint64
			switch state {
			case "pending":
				r.Chain.ReceiptFound = false
			case "immature":
				r.Chain.ReceiptFound = true
				r.Chain.ReceiptStatus = 1
			case "reverted":
				r.Chain.ReceiptFound = true
				r.Chain.Reverted = true
			}
			if err := validateFencedBatchTerminalPreflight5208(r, 3); err == nil {
				t.Fatal("accepted out-of-range nonterminal evidence")
			}
			r.Chain.Confirmations = 2
			if err := validateFencedBatchTerminalPreflight5208(r, 3); err != nil {
				t.Fatalf("rejected bounded nonterminal evidence: %v", err)
			}
		})
	}
}

func TestFencedBatchMissingReceiptClassification5222(t *testing.T) {
	for _, tc := range []struct {
		name      string
		confirmed bool
		reverted  bool
	}{
		{"confirmed without receipt", true, false},
		{"reverted without receipt", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &SendingRPCInspection{}
			r.Chain.Confirmed = tc.confirmed
			r.Chain.Reverted = tc.reverted
			if err := validateFencedBatchTerminalPreflight5208(r, 1); err == nil {
				t.Fatal("accepted missing receipt with terminal classification")
			}
		})
	}
}
