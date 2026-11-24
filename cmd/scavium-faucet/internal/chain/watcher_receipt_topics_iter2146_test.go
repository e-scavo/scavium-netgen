package chain

import (
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2146: malformed receipt logs must fail before a canonicality check,
// regardless of whether the chain reports a successful or reverted execution.
// A LOG4 remains valid; LOG5 is not an EVM operation.
func TestValidateReceiptEvidence2146TopicLimit(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		for _, count := range []int{0, 4, 5} {
			t.Run(strings.Join([]string{string(rune('0' + status)), string(rune('0' + count))}, "-"), func(t *testing.T) {
				topics := make([]common.Hash, count)
				r := &types.Receipt{Status: status, Logs: []*types.Log{{Topics: topics}}}
				err := validateReceiptEvidence676(r, "claim")
				if count > 4 && (err == nil || !strings.Contains(err.Error(), "topic limit")) {
					t.Fatalf("expected invalid topic count to fail closed, got %v", err)
				}
				if count <= 4 && err != nil {
					t.Fatalf("valid EVM topic count rejected: %v", err)
				}
			})
		}
	}
}
