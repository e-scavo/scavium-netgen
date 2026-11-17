package chain

import (
	"context"
	"strings"
	"testing"
)

func TestJournal803RejectsNilClientForValidEnvelope(t *testing.T) {
	valid := signedJournalRecord705(t, "claim803", 1)
	for _, client := range []ChainClient{nil, (*inspectionClient)(nil)} {
		reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{valid}}, client, 2)
		if err == nil || !strings.Contains(err.Error(), "missing chain inspection client") || reports != nil {
			t.Fatalf("nil client: reports=%+v err=%v", reports, err)
		}
	}
}

func TestJournal803InvalidEnvelopeDoesNotRequireClient(t *testing.T) {
	invalid := signedJournalRecord705(t, "invalid803", 1)
	invalid.Nonce++
	reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{invalid}}, nil, 2)
	if err != nil || len(reports) != 1 || reports[0].Err == nil {
		t.Fatalf("invalid record: reports=%+v err=%v", reports, err)
	}
}

func TestJournal803OversizedEnvelopeFailsBeforeRPC(t *testing.T) {
	oversized := signedJournalRecord705(t, "oversized803", 1)
	oversized.Signed = make([]byte, 128*1024+1)
	reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{oversized}}, nil, 2)
	if err != nil || len(reports) != 1 || reports[0].Err == nil || !strings.Contains(reports[0].Err.Error(), "envelope") {
		t.Fatalf("oversized record: reports=%+v err=%v", reports, err)
	}
}
