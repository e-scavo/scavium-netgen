package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Invalid activation boundaries must fail closed before any RPC, database
// lookup or audit mutation. In particular a nil context must never panic.
func TestAuthorityActivation843RejectsNilStoreAndContext(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	rpc := activationRPC{chainID: 31337}
	for _, tc := range []struct {
		name  string
		store *Store
		ctx   context.Context
	}{
		{"nil-store", nil, context.Background()},
		{"nil-context", s, nil},
		{"cancelled-context", s, cancelledActivationContext843()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.store.RevalidateAndEnableToken(tc.ctx, "token", "operator", rpc, 31337, 3, common.Hash{}); err == nil {
				t.Fatal("token activation accepted invalid boundary")
			}
			if err := tc.store.RevalidateAndEnableCampaign(tc.ctx, "campaign", "operator", rpc, 31337, 3, common.Hash{}); err == nil {
				t.Fatal("campaign activation accepted invalid boundary")
			}
		})
	}
}

func cancelledActivationContext843() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestAuthorityActivation843RejectsUninitializedStore(t *testing.T) {
	s := &Store{}
	rpc := activationRPC{chainID: 31337}
	if err := s.RevalidateAndEnableToken(context.Background(), "token", "operator", rpc, 31337, 3, common.Hash{}); err == nil {
		t.Fatal("token activation accepted uninitialized sqlite store")
	}
	if err := s.RevalidateAndEnableCampaign(context.Background(), "campaign", "operator", rpc, 31337, 3, common.Hash{}); err == nil {
		t.Fatal("campaign activation accepted uninitialized sqlite store")
	}
}
