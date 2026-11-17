package chain

import (
	"context"
	"errors"
	"testing"
)

// A canceled caller must not receive a completed recovery report even when
// every durable envelope was malformed and no RPC client was required.
func TestJournal805CanceledMalformedSnapshot(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	bad := signedJournalRecord705(t, "invalid805", 1)
	bad.Nonce++
	cancel()
	reports, err := InspectJournal(ctx, attemptSourceStub{records: []DurableAttemptRecord{bad}}, nil, 2)
	if !errors.Is(err, context.Canceled) || reports != nil {
		t.Fatalf("canceled journal returned reports=%+v err=%v", reports, err)
	}
}

func TestJournal805MalformedRecordsRemainLocalWithoutRPC(t *testing.T) {
	first := signedJournalRecord705(t, "first805", 1)
	second := signedJournalRecord705(t, "second805", 2)
	first.Nonce++
	second.ChainID = 0
	reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{first, second}}, nil, 2)
	if err != nil || len(reports) != 2 || reports[0].Err == nil || reports[1].Err == nil {
		t.Fatalf("malformed entries must remain per-claim: reports=%+v err=%v", reports, err)
	}
}
