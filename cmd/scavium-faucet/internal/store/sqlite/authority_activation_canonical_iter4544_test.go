package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestActivation4544RejectsAliasedIdentityBeforeRPC(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	for _, id := range []string{" token ", "\ttoken", "token\n"} {
		for _, key := range []string{"", "activation-4544"} {
			err := s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", nil, 31337, 2, common.Hash{}, key)
			if err == nil || !strings.Contains(err.Error(), "invalid token identity") {
				t.Fatalf("token id %q key %q: %v", id, key, err)
			}
			err = s.RevalidateAndEnableCampaignKey4330(ctx, id, "operator", nil, 31337, 2, common.Hash{}, key)
			if err == nil || !strings.Contains(err.Error(), "invalid campaign identity") {
				t.Fatalf("campaign id %q key %q: %v", id, key, err)
			}
		}
	}
}
