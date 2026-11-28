package worker

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type ackSuccessReadback3841 struct {
	*fakeQueue
	observed    bool
	inspectErr  error
	inspections int
}

func (q *ackSuccessReadback3841) InspectDurableAck2749(_ context.Context, _ string, _ common.Hash) (bool, error) {
	q.inspections++
	return q.observed, q.inspectErr
}
func TestWorker3841AckSuccessRequiresDurableReadback(t *testing.T) {
	for _, tc := range []struct {
		name           string
		observed       bool
		inspectErr     error
		shouldContinue bool
	}{
		{name: "commit missing"},
		{name: "readback unavailable", inspectErr: errors.New("readback interrupted")},
		{name: "commit confirmed", observed: true, shouldContinue: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &ackSuccessReadback3841{fakeQueue: &fakeQueue{claims: []domain.Claim{fakeClaim("first3841"), fakeClaim("second3841")}}, observed: tc.observed, inspectErr: tc.inspectErr}
			s := &evidenceSender2557{result: domain.Transaction{Hash: common.HexToHash("0x3841")}}
			err := New(q, s, DefaultConfig(), nil).processBatch(context.Background())
			if tc.shouldContinue {
				// The test sender deliberately reuses its hash; the second reservation
				// must stop at the existing duplicate-hash guard, after two sends.
				if err == nil || !strings.Contains(err.Error(), "reused transaction hash") || s.calls != 2 || q.inspections != 1 {
					t.Fatalf("unexpected confirmed flow: err=%v sends=%d inspections=%d", err, s.calls, q.inspections)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), "reconciliation required") || s.calls != 1 || q.inspections != 1 || len(q.failed) != 0 || len(q.claims) != 1 {
					t.Fatalf("unsafe ACK continuation: err=%v sends=%d inspections=%d", err, s.calls, q.inspections)
				}
				if tc.inspectErr != nil && !errors.Is(err, tc.inspectErr) {
					t.Fatalf("lost inspection cause: %v", err)
				}
			}
		})
	}
}
