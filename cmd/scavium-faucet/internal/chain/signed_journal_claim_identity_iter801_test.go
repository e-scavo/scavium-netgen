package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestJournal801RejectsAmbiguousClaimIdentityBeforeRPC(t *testing.T) {
	bad := []string{"", " ", " claim", "claim ", "claim\n", "claim\x00", "claim\u200b", "\tclaim", string([]byte{0xff, 0xfe})}
	for _, claim := range bad {
		t.Run(strings.ReplaceAll(strings.ReplaceAll(claim, "\n", "newline"), "\x00", "nul"), func(t *testing.T) {
			record := DurableAttemptRecord{ClaimID: claim, Hash: common.HexToHash("0x01"), ChainID: 31337}
			if err := ValidateJournalIdentities726(context.Background(), []DurableAttemptRecord{record}); err == nil {
				t.Fatal("ambiguous durable identity accepted")
			}
			reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{record}}, nil, 2)
			if err == nil || reports != nil {
				t.Fatalf("invalid identity inspected: reports=%v err=%v", reports, err)
			}
			if err := ValidateJournalEnvelopes729(context.Background(), []DurableAttemptRecord{record}); err == nil {
				t.Fatal("invalid identity accepted at precommit")
			}
		})
	}
}

func TestJournal801AcceptsOpaqueNonASCIIClaimID(t *testing.T) {
	record := DurableAttemptRecord{ClaimID: "reclamo-ñ-测试", Hash: common.HexToHash("0x01"), ChainID: 31337}
	if err := ValidateJournalIdentities726(context.Background(), []DurableAttemptRecord{record}); err != nil {
		t.Fatal(err)
	}
}

func TestJournal801CancellationWinsOverIdentityValidation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ValidateJournalIdentities726(ctx, []DurableAttemptRecord{{ClaimID: " ", Hash: common.HexToHash("0x01")}}); err != context.Canceled {
		t.Fatalf("cancellation lost: %v", err)
	}
}
