package sqlite

import (
	"context"
	"errors"
	"testing"
)

func TestTokenDisableAuthorityIter1KeyedVerified(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, [32]byte{}); err != nil {
		t.Fatal(err)
	}
	for _, keyed := range []bool{false, true} {
		var err error
		if keyed {
			err = s.DisableTokenWithAuditKey(ctx, id, "operator", "authority-iter1-key")
		} else {
			err = s.DisableTokenWithAudit(ctx, id, "operator")
		}
		if !errors.Is(err, ErrTokenDisableAuthorityConflict) {
			t.Fatalf("keyed=%v err=%v", keyed, err)
		}
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || !token.Enabled {
		t.Fatalf("token mutated: %+v %v", token, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE actor='operator' AND request_key='authority-iter1-key'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("receipt count=%d err=%v", count, err)
	}
}

// Iter5050: after an authorized disable, surviving registration evidence must
// not turn a repeated ordinary disable into an authority conflict. This is the
// same not-found/no-new-audit contract used by the in-memory adapter.
func TestTokenDisable5050DisabledTokenPrecedesAuthority(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, [32]byte{}); err != nil {
		t.Fatal(err)
	}
	// Simulate a previously disabled token while retaining immutable approval evidence.
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	for _, keyed := range []bool{false, true} {
		var err error
		if keyed {
			err = s.DisableTokenWithAuditKey(ctx, id, "operator", "disabled-5050")
		} else {
			err = s.DisableTokenWithAudit(ctx, id, "operator")
		}
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("keyed=%v: expected not found, got %v", keyed, err)
		}
	}
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_token_request_results WHERE request_key='disabled-5050'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("receipt count=%d err=%v", n, err)
	}
}
