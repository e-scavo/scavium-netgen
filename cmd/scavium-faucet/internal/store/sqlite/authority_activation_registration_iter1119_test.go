package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// A previously approved registration must still describe the catalog identity
// that is being activated, not merely share its token ID and addresses.
func TestAuthority1119RegistrationIdentityGuardsTokenActivation(t *testing.T) {
	for _, field := range []string{"symbol", "name", "decimals", "token_type"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			value := "INVALID"
			if field == "decimals" {
				value = "17"
			}
			if field == "token_type" {
				value = "native"
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET "+field+" = ? WHERE token_id = ?", value, id); err != nil {
				t.Fatal(err)
			}
			if err := s.RevalidateAndEnableToken(ctx, id, "operator", activationRPC{owner: owner, chainID: 31337}, 31337, 2, common.Hash{}); err == nil {
				t.Fatal("approved registration with mismatched identity activated token")
			}
			tok, err := s.GetFaucetToken(ctx, id)
			if err != nil || tok.Enabled {
				t.Fatalf("token mutated: %+v %v", tok, err)
			}
			var count int
			if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?", id).Scan(&count); err != nil || count != 0 {
				t.Fatalf("unexpected activation audit count=%d err=%v", count, err)
			}
		})
	}
}
