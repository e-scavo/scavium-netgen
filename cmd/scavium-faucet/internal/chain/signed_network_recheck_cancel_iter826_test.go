package chain

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// A missing receipt is ambiguous, not permission to rebroadcast. A provider
// which cancels the context on the subsequent network recheck must not turn
// that ambiguity into an apparently successful pending inspection.
type missingReceiptRecheck826 struct {
	inspectionClient
	cancel       context.CancelFunc
	chainCalls   int
	receiptCalls int
	failure      error
}

func (c *missingReceiptRecheck826) ChainID(ctx context.Context) (*big.Int, error) {
	c.chainCalls++
	if c.chainCalls == 2 {
		c.cancel()
		return nil, c.failure
	}
	return big.NewInt(31337), nil
}
func (c *missingReceiptRecheck826) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	c.receiptCalls++
	return nil, ethereum.NotFound
}
func TestInspectSignedAttempt826MissingReceiptRecheckCancellation(t *testing.T) {
	signed, hash := inspectionSigned(t)
	for _, tc := range []struct {
		name    string
		failure error
	}{
		{"transport", errors.New("network reset")},
		{"nil-response", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			rpc := &missingReceiptRecheck826{cancel: cancel, failure: tc.failure}
			got, err := InspectSignedAttempt(ctx, rpc, 31337, hash, signed, 2)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("expected cancellation after missing receipt, got %v", err)
			}
			if got.ReceiptFound || got.Confirmed || got.Reverted || got.Confirmations != 0 {
				t.Fatalf("published cancelled receipt evidence: %+v", got)
			}
			if rpc.chainCalls != 2 || rpc.receiptCalls != 1 {
				t.Fatalf("unexpected RPC order: chain=%d receipt=%d", rpc.chainCalls, rpc.receiptCalls)
			}
			// A new independent context must still report NotFound as unresolved;
			// it must never transform the absence of evidence into finality.
			stable := &inspectionClient{fakeClient: fakeClient{chainID: 31337}, receiptErr: ethereum.NotFound}
			pending, retryErr := InspectSignedAttempt(context.Background(), stable, 31337, hash, signed, 2)
			if retryErr != nil || pending.ReceiptFound || pending.Confirmed || pending.Reverted {
				t.Fatalf("unsafe pending retry: %+v %v", pending, retryErr)
			}
		})
	}
}

func TestValidateChainID826DeadlineTakesPrecedenceOverMisleadingProvider(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	rpc := &inspectionClient{fakeClient: fakeClient{chainID: 1}}
	err := ValidateChainID(ctx, rpc, 31337)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline, got %v", err)
	}
}
