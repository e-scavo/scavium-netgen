package chain

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter712: invalid event evidence must fail closed even while confirmations
// are still pending, before any terminal recovery classification is possible.
func TestSignedRecovery714RejectsMalformedInitialEvents(t *testing.T) {
	for _, tc := range []struct {
		name string
		logs []*types.Log
	}{
		{"nil-log", []*types.Log{nil}},
		{"removed-log", []*types.Log{{Removed: true}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, raw, hash := recoveryClient699(t)
			c.receipt.Logs = tc.logs
			out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 10)
			if err == nil || !strings.Contains(err.Error(), "receipt") || out.ReceiptFound || out.Confirmed || out.Reverted {
				t.Fatalf("accepted invalid initial events: %+v %v", out, err)
			}
			if c.receiptCalls != 1 {
				t.Fatalf("unexpected RPC reads: %d", c.receiptCalls)
			}
		})
	}
}

// Iter713: the second RPC observation must be checked independently.
func TestSignedRecovery714RejectsMalformedRecheckedEvents(t *testing.T) {
	for _, tc := range []struct {
		name string
		logs []*types.Log
	}{
		{"nil-log", []*types.Log{nil}},
		{"removed-log", []*types.Log{{Removed: true}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, raw, hash := recoveryClient699(t)
			copyReceipt := *c.receipt
			copyReceipt.Logs = tc.logs
			c.secondReceipt = &copyReceipt
			out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2)
			if err == nil || out.ReceiptFound || out.Confirmed || out.Reverted {
				t.Fatalf("accepted invalid second events: %+v %v", out, err)
			}
			if c.receiptCalls != 2 {
				t.Fatalf("unexpected RPC reads: %d", c.receiptCalls)
			}
		})
	}
}
func TestSignedRecovery714AcceptsStableValidEvents(t *testing.T) {
	c, raw, hash := recoveryClient699(t)
	c.receipt.Logs = []*types.Log{{}}
	out, err := InspectSignedAttempt(context.Background(), c, 31337, hash, raw, 2)
	if err != nil || !out.Confirmed || out.Reverted {
		t.Fatalf("rejected stable receipt events: %+v %v", out, err)
	}
}
