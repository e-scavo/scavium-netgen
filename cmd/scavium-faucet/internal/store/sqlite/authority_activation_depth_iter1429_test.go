package sqlite

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1429: neither token nor campaign activation may forward a confirmation
// depth that cannot be represented by the signed SQLite/RPC evidence contract.
// The rejection occurs before token/campaign lookup or any on-chain RPC.
func TestAuthorityActivation1429RejectsUnrepresentableDepth(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	rpc := activationRPC{chainID: 31337}
	for _, depth := range []uint64{0, math.MaxUint64} {
		if err := s.RevalidateAndEnableToken(context.Background(), "token", "admin", rpc, 31337, depth, common.Hash{}); err == nil || !strings.Contains(err.Error(), "missing activation inputs") {
			t.Fatalf("token depth %d: %v", depth, err)
		}
		if err := s.RevalidateAndEnableCampaign(context.Background(), "campaign", "admin", rpc, 31337, depth, common.Hash{}); err == nil || !strings.Contains(err.Error(), "missing campaign activation inputs") {
			t.Fatalf("campaign depth %d: %v", depth, err)
		}
	}
}
