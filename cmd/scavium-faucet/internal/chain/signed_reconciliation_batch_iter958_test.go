package chain

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"strings"
	"testing"
)

func TestBatch958RejectsInvalidClaimIDsWithoutRPC(t *testing.T) {
	attempts := []DurableSignedAttempt{{ClaimID: "ok"}, {ClaimID: " bad"}, {ClaimID: "bad\x00id"}, {ClaimID: "bad\u200bid"}, {ClaimID: strings.Repeat("x", 3), Signed: make([]byte, 128*1024+1)}}
	reports := InspectDurableAttempts(context.Background(), nil, attempts, 1)
	if len(reports) != len(attempts) {
		t.Fatalf("reports=%d", len(reports))
	}
	for i := 1; i < len(reports); i++ {
		if reports[i].Err == nil {
			t.Fatalf("attempt %d unexpectedly accepted", i)
		}
	}
}

type batchMutatingClient959 struct {
	inspectionClient
	mutate func()
	calls  int
}

func (c *batchMutatingClient959) TransactionReceipt(ctx context.Context, hash common.Hash) (*types.Receipt, error) {
	c.calls++
	if c.calls == 1 && c.mutate != nil {
		c.mutate()
	}
	return c.inspectionClient.TransactionReceipt(ctx, hash)
}
func TestBatch959FreezesLaterSignedEnvelopeBeforeRPC(t *testing.T) {
	signed, hash := inspectionSigned(t)
	attempts := []DurableSignedAttempt{{ClaimID: "first", Hash: hash, Signed: append([]byte(nil), signed...), ChainID: 31337}, {ClaimID: "second", Hash: hash, Signed: append([]byte(nil), signed...), ChainID: 31337}}
	client := &batchMutatingClient959{inspectionClient: inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: ethereum.NotFound}}
	client.mutate = func() {
		for i := range attempts[1].Signed {
			attempts[1].Signed[i] = 0
		}
	}
	reports := InspectDurableAttempts(context.Background(), client, attempts, 2)
	if len(reports) != 2 || client.calls != 2 {
		t.Fatalf("reports=%d calls=%d", len(reports), client.calls)
	}
	for i, r := range reports {
		if r.Err != nil || r.Inspection.Confirmed {
			t.Fatalf("report %d: %+v", i, r)
		}
	}
}
