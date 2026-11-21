package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1444: a committed resolved journal written by a separate SQLite handle
// must prevent reuse of its EVM hash, even when nonce and sender differ. The
// rejection must be durable and visible to a third reopened store.
func TestPrepare1444CrossConnectionResolvedHashBarrier(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var seq int
	var name, path string
	if err := first.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	hash, raw, sender := signedFixture93(t, 17)
	for _, id := range []string{"old1444", "new1444"} {
		if _, err := first.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := second.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('old1444',?,x'01',19,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, strings.ToUpper(hash.Hex()), common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if err := first.PrepareSignedTransaction(ctx, "new1444", hash, raw, 17, sender, 31337); err == nil || !strings.Contains(err.Error(), "hash already journaled") {
		t.Fatalf("cross-connection hash reused: %v", err)
	}
	third, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	var count int
	if err := third.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='new1444'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected journal: %d %v", count, err)
	}
	if _, err := second.db.ExecContext(ctx, `DELETE FROM signed_transaction_attempts WHERE claim_id='old1444'`); err != nil {
		t.Fatal(err)
	}
	if err := third.PrepareSignedTransaction(ctx, "new1444", hash, raw, 17, sender, 31337); err != nil {
		t.Fatalf("valid cross-connection preparation blocked: %v", err)
	}
}
