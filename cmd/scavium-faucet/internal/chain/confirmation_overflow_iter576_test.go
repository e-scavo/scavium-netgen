package chain

import (
	"context"
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter574: an inclusive depth at genesis must not wrap from 2^64 to zero.
func TestSigned574GenesisConfirmationOverflow(t *testing.T) {
	ref, raw := persistedFixture(t)
	c := &inspectionClient{fakeClient: fakeClient{chainID: 31337, blockNumber: math.MaxUint64}}
	receipt := &types.Receipt{TxHash: common.HexToHash(ref.TxHash), BlockHash: common.HexToHash(ref.TxHash), BlockNumber: big.NewInt(0), Status: types.ReceiptStatusSuccessful}
	c.receipt = receipt
	out, err := InspectSignedAttempt(context.Background(), c, 31337, receipt.TxHash, raw, 1)
	if err == nil || !strings.Contains(err.Error(), "overflow") || out.Confirmed {
		t.Fatalf("overflow accepted: %+v %v", out, err)
	}
}

// Iter575: the persisted final height must independently reject wraparound.
func TestPersisted575FinalHeightOverflow(t *testing.T) {
	c, ref, raw := fixtureFinalHeight573(t)
	c.heights = []uint64{0, math.MaxUint64}
	c.changingReceipt567.inspectionClient.fakeClient.blockNumber = 0
	c.header.Number = big.NewInt(0)
	c.receipt.BlockNumber = big.NewInt(0)
	c.receipt.BlockHash = c.header.Hash()
	out, err := InspectPersistedPayout(context.Background(), c, ref, raw, 1)
	if err == nil || out.Confirmed {
		t.Fatalf("overflow accepted: %+v %v", out, err)
	}
}

// Iter576: cancellation is always a failed inspection, never durable resolution.
func TestPersisted576CancelledBeforeInspection(t *testing.T) {
	c, ref, raw := fixtureFinalHeight573(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	out, err := InspectPersistedPayout(ctx, c, ref, raw, 1)
	if !errors.Is(err, context.Canceled) || out.Confirmed {
		t.Fatalf("cancelled inspection accepted: %+v %v", out, err)
	}
}
