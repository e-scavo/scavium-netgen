package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// A typed nil RPC must fail before catalog access, even if the token/campaign
// does not exist. This also ensures that nil-pointer methods are never invoked.
type nilActivationRPC984 struct{ activationRPC }

func TestAuthority984RejectsTypedNilRPCBeforeLookup(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var rpc *nilActivationRPC984
	for _, tc := range []struct {
		name     string
		activate func() error
	}{
		{"token", func() error {
			return s.RevalidateAndEnableToken(context.Background(), "missing-token", "admin", rpc, 31337, 3, common.Hash{})
		}},
		{"campaign", func() error {
			return s.RevalidateAndEnableCampaign(context.Background(), "missing-campaign", "admin", rpc, 31337, 3, common.Hash{})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.activate()
			if err == nil || !strings.Contains(err.Error(), "missing") || !strings.Contains(err.Error(), "inputs") {
				t.Fatalf("expected invalid-input rejection before lookup, got %v", err)
			}
		})
	}
}
