package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2104: a process restart cannot erase the signed journal's durable
// exclusion barrier. A fresh handle must reject a second preparation for the
// same claim, and must not alter the original signed transaction evidence.
func TestPrepare2104RestartPreservesSignedJournal(t *testing.T) {
	first := openTempStore(t)
	var seq int
	var name, path string
	if err := first.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('claim-2104',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := first.PrepareSignedTransaction(ctx, "claim-2104", signed.Hash(), raw, signed.Nonce(), sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	restarted, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	if err := restarted.PrepareSignedTransaction(ctx, "claim-2104", signed.Hash(), raw, signed.Nonce(), sender, 31337); err == nil {
		t.Fatal("restarted process bypassed durable preparation barrier")
	}
	var count int
	if err := restarted.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='claim-2104' AND tx_hash=? AND nonce=?`, signed.Hash().Hex(), signed.Nonce()).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("durable journal changed after rejected restart: %d", count)
	}
}
