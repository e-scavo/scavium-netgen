package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Recovery readers must agree on a single valid inventory without mutating
// durable evidence. The corruption cases are covered by iterations 878-881.
func TestSignedSnapshot882ReadersAgreeOnValidInventory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"resolved882", "pending882"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []string{"resolved882", "pending882"} {
		hash, signed, sender := signedFixture93(t, uint64(51+i))
		var err error
		if i == 0 {
			_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,?,?,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, hash.Hex(), signed, 51+i, sender.Hex())
		} else {
			_, err = s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,?,?,?,31337,'2026-01-03T00:00:00Z')`, id, hash.Hex(), signed, 51+i, sender.Hex())
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	count, err := s.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("count=%d err=%v", count, err)
	}
	attempts, err := s.ListUnresolvedSignedAttempts(ctx)
	if err != nil || len(attempts) != 1 || attempts[0].ClaimID != "pending882" {
		t.Fatalf("attempts=%v err=%v", attempts, err)
	}
	hash, signed, err := s.SignedTransactionAttempt(ctx, "pending882")
	if err != nil || hash != attempts[0].Hash || string(signed) != string(attempts[0].Signed) {
		t.Fatalf("lookup disagrees with listing: err=%v", err)
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&total); err != nil || total != 2 {
		t.Fatalf("readers mutated journal: total=%d err=%v", total, err)
	}
}
