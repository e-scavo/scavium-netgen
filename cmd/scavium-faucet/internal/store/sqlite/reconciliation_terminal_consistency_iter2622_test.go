package sqlite

import (
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestReconciliation2622RejectsContradictoryReceiptFlagsBeforeAnyCommit(t *testing.T) {
	good := chain.SignedAttemptReport{ClaimID: "good", Inspection: chain.SignedAttemptInspection{Hash: common.HexToHash("0x01"), ReceiptFound: true, Confirmed: true, ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 3, BlockHash: common.HexToHash("0x02"), ReceiptEvidenceHash: common.HexToHash("0x03"), BlockNumber: 100, GasUsed: 21000}}
	for _, tc := range []struct {
		name   string
		mutate func(*chain.SignedAttemptInspection)
	}{
		{"success-with-failed-status", func(v *chain.SignedAttemptInspection) { v.ReceiptStatus = types.ReceiptStatusFailed }},
		{"success-and-reverted", func(v *chain.SignedAttemptInspection) { v.Reverted = true }},
		{"success-without-receipt", func(v *chain.SignedAttemptInspection) { v.ReceiptFound = false }},
		{"reverted-with-success-status", func(v *chain.SignedAttemptInspection) { v.Confirmed = false; v.Reverted = true }},
		{"reverted-without-receipt", func(v *chain.SignedAttemptInspection) {
			v.Confirmed = false
			v.Reverted = true
			v.ReceiptFound = false
			v.ReceiptStatus = types.ReceiptStatusFailed
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := good
			bad.ClaimID = "bad"
			bad.Inspection.Hash = common.HexToHash("0x04")
			tc.mutate(&bad.Inspection)
			for _, batch := range [][]chain.SignedAttemptReport{{good, bad}, {bad, good}} {
				if err := validateReconciliationReports2620(batch, 3); err == nil {
					t.Fatal("contradictory receipt accepted")
				}
			}
		})
	}
	if err := validateReconciliationReports2620([]chain.SignedAttemptReport{good, {ClaimID: "pending"}}, 3); err != nil {
		t.Fatalf("legitimate pending receipt rejected: %v", err)
	}
}

// Iter2623: the stricter consistency gate must preserve legitimate reverted
// and immature evidence as unresolved, not promote it to a confirmation.
func TestReconciliation2623PreservesNonfinalAndRevertedEvidence(t *testing.T) {
	cases := []struct {
		name       string
		inspection chain.SignedAttemptInspection
	}{
		{"reverted", chain.SignedAttemptInspection{Hash: common.HexToHash("0x11"), ReceiptFound: true, Reverted: true, ReceiptStatus: types.ReceiptStatusFailed, Confirmations: 10}},
		{"immature-success", chain.SignedAttemptInspection{Hash: common.HexToHash("0x12"), ReceiptFound: true, ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 1}},
		{"receipt-missing", chain.SignedAttemptInspection{Hash: common.HexToHash("0x13")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateReconciliationReports2620([]chain.SignedAttemptReport{{ClaimID: "unresolved", Inspection: tc.inspection}}, 3); err != nil {
				t.Fatalf("valid unresolved evidence rejected: %v", err)
			}
		})
	}
}

// Iter2624: malformed status must fail the entire preflight, including when
// the offending report follows an otherwise valid confirmation.
func TestReconciliation2624RejectsUnknownReceiptStatus(t *testing.T) {
	valid := chain.SignedAttemptReport{ClaimID: "valid", Inspection: chain.SignedAttemptInspection{
		Hash: common.HexToHash("0x21"), ReceiptFound: true, Confirmed: true,
		ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 4,
		BlockHash: common.HexToHash("0x22"), ReceiptEvidenceHash: common.HexToHash("0x23"), BlockNumber: 100, GasUsed: 21000,
	}}
	for _, confirmed := range []bool{false, true} {
		invalid := chain.SignedAttemptReport{ClaimID: "invalid", Inspection: chain.SignedAttemptInspection{
			Hash: common.HexToHash("0x24"), ReceiptFound: true, Confirmed: confirmed,
			ReceiptStatus: 2, Confirmations: 4,
		}}
		for _, batch := range [][]chain.SignedAttemptReport{{valid, invalid}, {invalid, valid}} {
			if err := validateReconciliationReports2620(batch, 3); err == nil {
				t.Fatal("unknown receipt status passed preflight")
			}
		}
	}
}

// Iter2625: known status values must remain compatible with the existing
// conservative treatment of immature and reverted receipts.
func TestReconciliation2625KnownStatusesRemainCompatible(t *testing.T) {
	cases := []chain.SignedAttemptInspection{
		{Hash: common.HexToHash("0x31"), ReceiptFound: true, ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 1},
		{Hash: common.HexToHash("0x32"), ReceiptFound: true, Reverted: true, ReceiptStatus: types.ReceiptStatusFailed, Confirmations: 8},
		{Hash: common.HexToHash("0x33")},
	}
	for i, inspection := range cases {
		if err := validateReconciliationReports2620([]chain.SignedAttemptReport{{ClaimID: "pending", Inspection: inspection}}, 3); err != nil {
			t.Fatalf("valid nonfinal case %d rejected: %v", i, err)
		}
	}
}
