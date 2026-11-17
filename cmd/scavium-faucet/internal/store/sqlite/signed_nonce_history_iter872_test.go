package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

func TestPrepareSigned872RejectsResolvedNonceReuseAcrossClaims(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, payload, sender := signedFixture93(t, 7)
	for _, id := range []string{"first872", "second872"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
			t.Fatal(err)
		}
	}
	// A historical resolved transaction with a different hash still owns the nonce.
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('first872',?,x'01',7,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, common.HexToHash("0xabc123").Hex(), strings.ToLower(sender.Hex())); err != nil {
		t.Fatal(err)
	}
	err := s.PrepareSignedTransaction(ctx, "second872", hash, payload, 7, sender, 31337)
	if err == nil || !strings.Contains(err.Error(), "already journaled") {
		t.Fatalf("nonce reused: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='second872'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("journal modified: %d %v", count, err)
	}
	// A distinct nonce must not be rejected by this historical record.
	hash2, payload2, sender2 := signedFixture93(t, 8)
	if err := s.PrepareSignedTransaction(ctx, "second872", hash2, payload2, 8, sender2, 31337); err != nil {
		t.Fatalf("distinct nonce rejected: %v", err)
	}
}
