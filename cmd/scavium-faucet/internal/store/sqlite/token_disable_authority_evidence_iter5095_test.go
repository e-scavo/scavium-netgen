package sqlite

import (
	"context"
	"testing"
)

// The authority predicate is shared by ordinary disables and durable replays.
// A new verified registration must change the result within a new transaction.
func TestTokenDisable5095SharedAuthorityEvidence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "token5095"
	seedToken4459(t, s, id)
	check := func(want bool) {
		t.Helper()
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		got, err := tokenDisableAuthorityEvidence5094(ctx, tx, id)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("authority evidence=%v want=%v", got, want)
		}
	}
	check(false)
	_, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations
 (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at)
 VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, "reg5095", id, "TKN", "Token", "erc20", "", 18, "1", "", "", "approved", "verified_role_onchain", "", "", "", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	check(true)
	_, err = s.db.ExecContext(ctx, `UPDATE token_registrations SET reason='legacy_import' WHERE id='reg5095'`)
	if err != nil {
		t.Fatal(err)
	}
	check(false)
}
