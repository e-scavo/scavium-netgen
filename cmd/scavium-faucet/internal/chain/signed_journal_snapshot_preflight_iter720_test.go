package chain

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The RPC adapter is allowed to retain a reference to the source's memory.
// It must not be able to corrupt the next durable attempt while the first is
// being inspected.
type mutateJournalSourceRPC720 struct {
	*inspectionClient
	next  *[]byte
	calls int
}

func (c *mutateJournalSourceRPC720) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.calls++
	if c.next != nil {
		for i := range *c.next {
			(*c.next)[i] = 0
		}
		c.next = nil
	}
	return nil, ethereum.NotFound
}
func TestJournal720FreezesSignedBytesBeforeRPC(t *testing.T) {
	first := signedJournalRecord705(t, "first", 1)
	second := signedJournalRecord705(t, "second", 2)
	client := &mutateJournalSourceRPC720{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337}}, next: &second.Signed}
	reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{first, second}}, client, 2)
	if err != nil || len(reports) != 2 || reports[0].Err != nil || reports[1].Err != nil || client.calls != 2 {
		t.Fatalf("mutable source affected recovery: reports=%+v err=%v calls=%d", reports, err, client.calls)
	}
}
func TestJournal720PreflightsAllEnvelopesBeforeRPC(t *testing.T) {
	first := signedJournalRecord705(t, "first", 1)
	second := signedJournalRecord705(t, "second", 2)
	second.Signed[0] ^= 0xff
	client := &mutateJournalSourceRPC720{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337}}}
	reports, err := InspectJournal(context.Background(), attemptSourceStub{records: []DurableAttemptRecord{first, second}}, client, 2)
	if err != nil || len(reports) != 2 || reports[0].Err != nil || reports[1].Err == nil || client.calls != 1 {
		t.Fatalf("preflight failed: reports=%+v err=%v calls=%d", reports, err, client.calls)
	}
	if !strings.Contains(reports[1].Err.Error(), "decode") && !strings.Contains(reports[1].Err.Error(), "mismatch") {
		t.Fatalf("unexpected preflight error: %v", reports[1].Err)
	}
}
func TestJournal720SourceFailureDoesNotProduceReports(t *testing.T) {
	reports, err := InspectJournal(context.Background(), attemptSourceStub{err: errors.New("database unavailable")}, nil, 2)
	if err == nil || len(reports) != 0 {
		t.Fatalf("source failure returned reports: %+v %v", reports, err)
	}
}
