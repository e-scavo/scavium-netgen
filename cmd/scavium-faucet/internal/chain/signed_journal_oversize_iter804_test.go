package chain

import (
	"context"
	"strings"
	"testing"
)

// An oversized payload is discarded while freezing the source. Its original
// size must nevertheless survive as an invalid-envelope classification.
func TestJournal804OversizedPayloadPreservesClassification(t *testing.T) {
	a := signedJournalRecord705(t, "oversize804", 1)
	a.Signed = make([]byte, 128*1024+1)
	reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{a}}, nil, 2)
	if err != nil || len(reports) != 1 || reports[0].Err == nil || !strings.Contains(reports[0].Err.Error(), "payload too large") {
		t.Fatalf("expected explicit oversize rejection, reports=%+v err=%v", reports, err)
	}
}

func TestJournal804OversizedPayloadCannotMaskMissingClient(t *testing.T) {
	valid := signedJournalRecord705(t, "valid804", 1)
	oversized := signedJournalRecord705(t, "oversize804", 2)
	oversized.Signed = make([]byte, 128*1024+1)
	for _, records := range [][]DurableAttemptRecord{{oversized, valid}, {valid, oversized}} {
		reports, err := InspectJournal(context.Background(), attemptSourceStub{records: records}, nil, 2)
		if reports != nil || err == nil || !strings.Contains(err.Error(), "missing chain inspection client") {
			t.Fatalf("valid record requires client even alongside oversize: reports=%+v err=%v", reports, err)
		}
	}
}

func TestJournal804MultipleOversizedEnvelopesRemainPerClaimErrors(t *testing.T) {
	first := signedJournalRecord705(t, "first804", 1)
	second := signedJournalRecord705(t, "second804", 2)
	first.Signed = make([]byte, 128*1024+1)
	second.Signed = make([]byte, 128*1024+2)
	reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{first, second}}, nil, 2)
	if err != nil || len(reports) != 2 {
		t.Fatalf("expected two per-claim errors: reports=%+v err=%v", reports, err)
	}
	for _, report := range reports {
		if report.Err == nil || !strings.Contains(report.Err.Error(), "payload too large") {
			t.Fatalf("expected size-specific failure for %q: %v", report.ClaimID, report.Err)
		}
	}
}
