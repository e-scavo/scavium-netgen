package chain

import (
	"context"
	"strings"
	"testing"
)

type nilSource800 struct{}

func (*nilSource800) ListUnresolvedSignedAttempts(context.Context) ([]DurableAttemptRecord, error) {
	panic("typed nil journal source invoked")
}

func TestInspectJournal800RejectsTypedNilSourceBeforeRPC(t *testing.T) {
	var source *nilSource800
	reports, err := InspectJournal(context.Background(), source, nil, 2)
	if err == nil || !strings.Contains(err.Error(), "missing durable attempt source") || reports != nil {
		t.Fatalf("typed nil journal source: reports=%+v err=%v", reports, err)
	}
}

func TestInspectJournal800RejectsNilSource(t *testing.T) {
	reports, err := InspectJournal(context.Background(), nil, nil, 2)
	if err == nil || reports != nil {
		t.Fatalf("nil journal source: reports=%+v err=%v", reports, err)
	}
}

func TestInspectJournal800AllowsEmptyNonNilSource(t *testing.T) {
	reports, err := InspectJournal(context.Background(), attemptSourceStub{}, nil, 2)
	if err != nil || len(reports) != 0 {
		t.Fatalf("empty journal source: reports=%+v err=%v", reports, err)
	}
}
