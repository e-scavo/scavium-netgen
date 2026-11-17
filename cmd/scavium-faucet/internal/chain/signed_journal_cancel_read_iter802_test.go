package chain

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

type cancelDuringJournalRead802 struct {
	cancel  context.CancelFunc
	readErr error
	records []DurableAttemptRecord
}

func (s cancelDuringJournalRead802) ListUnresolvedSignedAttempts(context.Context) ([]DurableAttemptRecord, error) {
	s.cancel()
	return s.records, s.readErr
}

func TestInspectJournal802ReadCancellationPrecedesStorageError(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"read-error", errors.New("sqlite read failed")},
		{"partial-success", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			source := cancelDuringJournalRead802{cancel: cancel, readErr: tc.err,
				records: []DurableAttemptRecord{{ClaimID: "claim", Hash: common.HexToHash("0x01")}}}
			reports, err := InspectJournal(ctx, source, nil, 2)
			if !errors.Is(err, context.Canceled) || reports != nil {
				t.Fatalf("canceled journal read published snapshot: reports=%+v err=%v", reports, err)
			}
		})
	}
}

func TestInspectJournal802StorageFailurePreservedWithoutCancellation(t *testing.T) {
	sentinel := errors.New("sqlite read failed")
	reports, err := InspectJournal(context.Background(), attemptSourceStub{err: sentinel}, nil, 2)
	if reports != nil || !errors.Is(err, sentinel) || !strings.Contains(err.Error(), "read durable signed attempts") {
		t.Fatalf("storage error was lost: reports=%+v err=%v", reports, err)
	}
}

func TestJournal802CrossChainNonceIsNotCollision(t *testing.T) {
	sender := common.HexToAddress("0x1234")
	first := DurableAttemptRecord{ClaimID: "first", Hash: common.HexToHash("0x01"), Sender: sender, ChainID: 1, Nonce: 3}
	second := DurableAttemptRecord{ClaimID: "second", Hash: common.HexToHash("0x02"), Sender: sender, ChainID: 2, Nonce: 3}
	if err := ValidateJournalIdentities726(context.Background(), []DurableAttemptRecord{first, second}); err != nil {
		t.Fatalf("cross-chain nonce incorrectly treated as duplicate: %v", err)
	}
	second.ChainID = first.ChainID
	if err := ValidateJournalIdentities726(context.Background(), []DurableAttemptRecord{first, second}); err == nil {
		t.Fatal("same-chain signer nonce collision accepted")
	}
}
