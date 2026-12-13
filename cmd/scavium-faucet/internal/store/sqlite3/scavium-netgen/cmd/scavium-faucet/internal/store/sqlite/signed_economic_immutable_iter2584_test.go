package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// A direct SQL writer cannot change the asset or recipient of a versioned
// payout after the signed journal is durable. Ordinary state transitions and
// historical repair remain possible.
func TestSignedEconomic2584ImmutableAfterJournalAndReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "economic.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_symbol,token_type,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES ('v2584','0x1234567890123456789012345678901234567890','asset','SCAV','native','123','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`)
	if err != nil {
		t.Fatal(err)
	}
	// Before a journal exists the existing recovery/repair contract is unchanged.
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET amount_wei='124' WHERE id='v2584'`); err != nil {
		t.Fatal(err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('v2584','0x1234',x'01',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, column := range []string{"address", "amount_wei", "token_type", "token_address", "token_id", "token_decimals", "token_symbol"} {
		_, err = s.db.ExecContext(ctx, `UPDATE requests SET `+column+`=? WHERE id='v2584'`, "tampered")
		if err == nil || !strings.Contains(err.Error(), "signed payout economic reservation is immutable") {
			t.Fatalf("%s mutation: %v", column, err)
		}
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET status='sent', updated_at='2026-01-02T00:00:00Z' WHERE id='v2584'`); err != nil {
		t.Fatalf("ordinary transition: %v", err)
	}
	var amount string
	if err = s.db.QueryRowContext(ctx, `SELECT amount_wei FROM requests WHERE id='v2584'`).Scan(&amount); err != nil || amount != "124" {
		t.Fatalf("amount after attempted tamper %q: %v", amount, err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES ('legacy2584','0x1234567890123456789012345678901234567890','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET amount_wei='2' WHERE id='legacy2584'`); err != nil {
		t.Fatalf("legacy repair: %v", err)
	}
}

// Iter2585: a second connection cannot rewrite a committed payout snapshot.
// A no-op update must remain legal for idempotent state-machine operations.
func TestSignedEconomic2585CrossConnectionNoOp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cross.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	_, err = first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('cross2585','0x1234567890123456789012345678901234567890','99','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = first.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('cross2585','0x1234',x'01',1,'0x1234567890123456789012345678901234567890',1,'2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = second.db.ExecContext(ctx, `UPDATE requests SET amount_wei='99' WHERE id='cross2585'`); err != nil {
		t.Fatalf("idempotent write: %v", err)
	}
	if _, err = second.db.ExecContext(ctx, `UPDATE requests SET amount_wei='100' WHERE id='cross2585'`); err == nil || !strings.Contains(err.Error(), "signed payout economic reservation is immutable") {
		t.Fatalf("cross-connection tamper: %v", err)
	}
	var amount string
	if err = first.db.QueryRowContext(ctx, `SELECT amount_wei FROM requests WHERE id='cross2585'`).Scan(&amount); err != nil || amount != "99" {
		t.Fatalf("cross-connection snapshot %q: %v", amount, err)
	}
}
