package chain

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"testing"
	"time"
)

type cancelDuringFreeze981 struct{ checks int }

func (c *cancelDuringFreeze981) Deadline() (time.Time, bool) { return time.Time{}, false }
func (c *cancelDuringFreeze981) Done() <-chan struct{}       { return nil }
func (c *cancelDuringFreeze981) Value(any) any               { return nil }
func (c *cancelDuringFreeze981) Err() error {
	c.checks++
	if c.checks >= 4 {
		return context.Canceled
	}
	return nil
}

func TestBatch981CancellationDuringFreezePreservesAllClaimIDs(t *testing.T) {
	ctx := &cancelDuringFreeze981{}
	attempts := []DurableSignedAttempt{
		{ClaimID: "first", Hash: common.HexToHash("0x01"), ChainID: 1, Signed: make([]byte, 128*1024)},
		{ClaimID: "second", Hash: common.HexToHash("0x02"), ChainID: 1, Signed: make([]byte, 128*1024)},
		{ClaimID: "third", Hash: common.HexToHash("0x03"), ChainID: 1, Signed: make([]byte, 128*1024)},
	}
	reports := InspectDurableAttempts(ctx, nil, attempts, 1)
	if len(reports) != len(attempts) {
		t.Fatalf("reports=%d", len(reports))
	}
	for i, r := range reports {
		if r.ClaimID != attempts[i].ClaimID || !errors.Is(r.Err, context.Canceled) {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}
