package chain

import (
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2147: the bloom must describe the very logs that will be used as
// canonical receipt evidence; two agreeing RPC reads cannot authenticate a
// consistently forged bloom. Preserve omitted (zero) historical blooms.
func TestValidateReceiptEvidence2147BloomConsistency(t *testing.T) {
	for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
		r := &types.Receipt{Status: status, Logs: []*types.Log{{Address: common.HexToAddress("0x1234"), Topics: []common.Hash{common.HexToHash("0x5678")}}}}
		r.Bloom = types.CreateBloom(r)
		if err := validateReceiptEvidence676(r, "claim"); err != nil {
			t.Fatalf("valid bloom rejected: %v", err)
		}
		r.Bloom[0] ^= 1
		if err := validateReceiptEvidence676(r, "claim"); err == nil || !strings.Contains(err.Error(), "bloom") {
			t.Fatalf("forged bloom accepted: %v", err)
		}
		r.Bloom = types.Bloom{}
		if err := validateReceiptEvidence676(r, "claim"); err != nil {
			t.Fatalf("omitted legacy bloom rejected: %v", err)
		}
	}
}
