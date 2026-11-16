package chain

import (
	"context"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// The third receipt read (first post-inspection observation) must match the
// initial two, even when the fourth agrees with the third.
type crossPassClient741 struct {
	*persistedDrift735
}

func (c *crossPassClient741) TransactionReceipt(ctx context.Context, h common.Hash) (*types.Receipt, error) {
	c.reads++
	if c.reads >= 3 {
		r := snapshotReceipt685(c.inspectionClient.receipt)
		r.CumulativeGasUsed++
		return r, nil
	}
	return c.inspectionClient.TransactionReceipt(ctx, h)
}
func TestPersisted741RejectsStableButDifferentPostInspectionEvidence(t *testing.T) {
	ref, raw := persistedFixture(t)
	header := &types.Header{Number: big.NewInt(50)}
	receipt := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: header.Hash(), BlockNumber: big.NewInt(50), Status: types.ReceiptStatusSuccessful, GasUsed: 21000, CumulativeGasUsed: 21000}
	c := &crossPassClient741{persistedDrift735: &persistedDrift735{inspectionClient: &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: 51}, receipt: receipt}, header: header}}
	got, err := InspectPersistedPayout(context.Background(), c, ref, raw, 2)
	if err == nil || got.Confirmed {
		t.Fatalf("cross-pass drift accepted: %+v err=%v reads=%d", got, err, c.reads)
	}
	if c.reads != 3 {
		t.Fatalf("expected early rejection after third read, got %d", c.reads)
	}
}
func TestReceiptEvidenceDigest741StableAndSensitive(t *testing.T) {
	r := &types.Receipt{BlockNumber: big.NewInt(3), CumulativeGasUsed: 100}
	first, err := receiptEvidenceDigest739(r)
	if err != nil {
		t.Fatal(err)
	}
	second, err := receiptEvidenceDigest739(snapshotReceipt685(r))
	if err != nil || first != second {
		t.Fatalf("unstable digest: %v", err)
	}
	r.CumulativeGasUsed++
	changed, err := receiptEvidenceDigest739(r)
	if err != nil || changed == first {
		t.Fatalf("digest ignored execution change: %v", err)
	}
	if _, err := receiptEvidenceDigest739(nil); err == nil {
		t.Fatal("nil receipt accepted")
	}
}
