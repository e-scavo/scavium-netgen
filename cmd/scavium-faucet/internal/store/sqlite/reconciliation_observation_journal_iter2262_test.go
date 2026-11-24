package sqlite

import (
	"context"
	"testing"
)

// Iter2262: a TEXT claim ID and a BLOB claim ID with identical bytes are
// distinct SQLite values. Snapshot keys must retain their physical types.
func TestObservation2262JournalTypedIdentity(t *testing.T) {
	s, _ := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	for i, identity := range []string{"'typed2262'", "CAST('typed2262' AS BLOB)"} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (`+identity+`,'0x0000000000000000000000000000000000000001','1','confirmed','2025-01-01T00:00:00Z','2025-01-01T00:00:00Z')`); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (`+identity+`,? ,x'0102',1,'0x0000000000000000000000000000000000000001',31337,'2025-01-01T00:00:00Z','2025-01-02T00:00:00Z')`, []string{"0x1234", "0x5678"}[i]); err != nil {
			t.Fatal(err)
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	before, err := snapshotObservationJournal2255(ctx, tx)
	if err != nil {
		t.Fatal(err)
	}
	var typed int
	for key := range before {
		if key == "747970656432323632:text" || key == "747970656432323632:blob" {
			typed++
		}
	}
	if typed != 2 {
		t.Fatalf("TEXT/BLOB identities collapsed: %v", before)
	}
}
