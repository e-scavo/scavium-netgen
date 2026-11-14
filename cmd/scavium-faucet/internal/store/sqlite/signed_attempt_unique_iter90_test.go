package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

func TestSingleUnresolvedSignedAttemptDatabaseInvariant90(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	addr := common.HexToAddress("0x1234")
	for _, id := range []string{"unique-90-a", "unique-90-b"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, addr.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	// Bypass the application-level guard to prove the schema itself enforces
	// the invariant for independent connections/processes.
	insert := `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,7,?,31337,'2026-01-01T00:00:00Z')`
	if _, err := s.db.ExecContext(ctx, insert, "unique-90-a", common.HexToHash("0x11").Hex(), []byte{1}, addr.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, insert, "unique-90-b", common.HexToHash("0x22").Hex(), []byte{2}, addr.Hex()); err == nil {
		t.Fatal("database accepted two unresolved signed attempts")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='unique-90-a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, insert, "unique-90-b", common.HexToHash("0x22").Hex(), []byte{2}, addr.Hex()); err != nil {
		t.Fatalf("resolved journal must free unique slot: %v", err)
	}
}
