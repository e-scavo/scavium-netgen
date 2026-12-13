package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// A persisted activation receipt must never be treated as permission to
// replay a different mutation or to accept malformed durable identifiers.
func TestAuthority4337RejectControlCharacterKeys(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	for _, key := range []string{"bad\nkey", "bad\x00key", "bad\tkey", strings.Repeat("a", 201)} {
		if err := s.RevalidateAndEnableTokenKey4330(context.Background(), id, "operator", rpc, 31337, 2, common.Hash{}, key); err == nil {
			t.Fatalf("accepted invalid key %q", key)
		}
	}
	token, err := s.GetFaucetToken(context.Background(), id)
	if err != nil || token.Enabled {
		t.Fatalf("invalid keys mutated token: %v %+v", err, token)
	}
}

func TestAuthority4338ReplayRequiresFreshAuthority(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	id, _, owner := setupActivationToken(t, s)
	good := activationRPC{owner: owner, chainID: 31337}
	ctx := context.Background()
	activate := func(rpc activationRPC) error {
		return s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, "revocation-4338")
	}
	if err := activate(good); err != nil {
		t.Fatal(err)
	}
	revoked := activationRPC{owner: common.HexToAddress("0x000000000000000000000000000000000000badd"), chainID: 31337}
	if err := activate(revoked); err == nil {
		t.Fatal("replay bypassed fresh authority")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='token' AND request_key='revocation-4338'").Scan(&count); err != nil || count != 1 {
		t.Fatalf("receipt count=%d err=%v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?", id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit count=%d err=%v", count, err)
	}
}
