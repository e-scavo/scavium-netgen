package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Invalid direct-store keys must be rejected before invoking the authority RPC.
func TestAuthority4477ActivationKeysMatchAdminBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	ctx := context.Background()
	for _, key := range []string{" key", "key ", "key,alias", "key\nline", "key\tline", "key\x7f", strings.Repeat("a", 129), "é"} {
		if err := s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, key); err == nil {
			t.Fatalf("token accepted key %q", key)
		}
		if err := s.RevalidateAndEnableCampaignKey4330(ctx, "missing-campaign", "operator", rpc, 31337, 2, common.Hash{}, key); err == nil || err.Error() != "invalid verified activation key" {
			t.Fatalf("campaign key %q: %v", key, err)
		}
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || token.Enabled {
		t.Fatalf("invalid keys enabled token: %+v %v", token, err)
	}
	var n int
	for _, q := range []string{"SELECT COUNT(*) FROM admin_verified_activation_results", "SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated'"} {
		if err := s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 0 {
			t.Fatalf("unexpected effects: %s %d %v", q, n, err)
		}
	}
}
