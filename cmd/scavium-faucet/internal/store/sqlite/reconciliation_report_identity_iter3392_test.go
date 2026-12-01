package sqlite

import (
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3392: malformed opaque keys must fail the entire initial precommit
// report batch, even when the malformed report would otherwise remain pending.
func TestReconciliation3392ReportIdentityFailsClosed(t *testing.T) {
	good := chain.SignedAttemptReport{ClaimID: "good", Inspection: chain.SignedAttemptInspection{Hash: common.HexToHash("0x11"), ReceiptFound: true, Confirmed: true, ReceiptStatus: types.ReceiptStatusSuccessful, Confirmations: 3, BlockHash: common.HexToHash("0x22"), ReceiptEvidenceHash: common.HexToHash("0x33"), BlockNumber: 100, GasUsed: 21000}}
	for _, id := range []string{"", " bad", "bad ", "ba\u200bd", "ba\ufffdd", "ba\x00d", "ba\nd", "ba" + string([]byte{0xff})} {
		for _, reports := range [][]chain.SignedAttemptReport{{good, {ClaimID: id}}, {{ClaimID: id}, good}} {
			if err := validateReconciliationReports2620(reports, 3); err == nil {
				t.Fatalf("accepted identity %q", id)
			}
		}
	}
	if err := validateReconciliationReports2620([]chain.SignedAttemptReport{good, {ClaimID: "pending"}}, 3); err != nil {
		t.Fatal(err)
	}
}

// Iter3393: malformed identities are rejected at the shared uniqueness gate,
// not only by the outer orchestrator, and do not alias a valid opaque key.
func TestReconciliation3393ReportIdentityUniquenessGate(t *testing.T) {
	for _, id := range []string{"valid\u200b", "valid\ufffd", "valid" + string([]byte{0xfe}), "valid\t"} {
		if err := validateUniqueReconciliationReports2616([]chain.SignedAttemptReport{{ClaimID: "valid"}, {ClaimID: id}}); err == nil {
			t.Fatalf("accepted alias %q", id)
		}
	}
	if err := validateUniqueReconciliationReports2616([]chain.SignedAttemptReport{{ClaimID: "valid"}, {ClaimID: "other"}}); err != nil {
		t.Fatal(err)
	}
}
