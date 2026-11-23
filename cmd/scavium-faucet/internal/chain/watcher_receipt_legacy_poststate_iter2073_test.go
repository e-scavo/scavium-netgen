package chain

import (
	"github.com/ethereum/go-ethereum/core/types"
	"testing"
)

// Iter2073: compatibility fence for the legacy RPC/test adapter contract.
// Historical recovery tests intentionally provide opaque PostState byte slices
// of non-root lengths to exercise mutation detection. Do not introduce a
// strict 32-byte rule in the shared receipt validator without first migrating
// those adapters and proving real-RPC receipt compatibility end to end.
func TestWatcherReceiptLegacyPostStateCompatibilityIter2073(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusFailed, types.ReceiptStatusSuccessful} {
		for _, n := range []int{0, 1, 2, 31, 32, 33} {
			r := &types.Receipt{Status: status, PostState: make([]byte, n)}
			if err := validateReceiptEvidence676(r, "legacy-adapter"); err != nil {
				t.Fatalf("legacy adapter post-state status=%d length=%d: %v", status, n, err)
			}
		}
	}
}
