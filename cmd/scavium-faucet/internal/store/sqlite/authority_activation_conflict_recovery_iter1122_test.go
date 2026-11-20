package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// The activation gate must reject every conflicting identity field, but allow
// a later activation after the conflicting approval has been revoked.
func TestAuthority1122ConflictingApprovalFieldsAndRecovery(t *testing.T) {
	for _, field := range []string{"symbol", "name", "decimals", "token_type", "owner_address", "token_address"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			id, _, owner := setupActivationToken(t, s)
			_, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) SELECT 'conflict-1122',token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE token_id=? LIMIT 1`, id)
			if err != nil {
				t.Fatal(err)
			}
			value := "CHANGED"
			switch field {
			case "decimals":
				value = "17"
			case "token_type":
				value = "native"
			case "owner_address":
				value = "0x3333333333333333333333333333333333333333"
			case "token_address":
				value = "0x4444444444444444444444444444444444444444"
			}
			if _, err = s.db.ExecContext(ctx, "UPDATE token_registrations SET "+field+"=? WHERE id='conflict-1122'", value); err != nil {
				t.Fatal(err)
			}
			rpc := activationRPC{owner: owner, chainID: 31337}
			if err = s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err == nil {
				t.Fatal("conflicting approval accepted")
			}
			if _, err = s.db.ExecContext(ctx, "UPDATE token_registrations SET status='rejected',reason='conflict_revoked' WHERE id='conflict-1122'"); err != nil {
				t.Fatal(err)
			}
			if err = s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
				t.Fatalf("activation after revocation failed: %v", err)
			}
		})
	}
}
