package sqlite

import (
	"context"
	"testing"
)

// A durable confirmation can be corrected while RPC is in flight. An old
// observation must not resolve or open an alert against a different block.
func TestCanonicalProof2963RejectsStaleBlockIdentity(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	var hash, block string
	var height int64
	if err := s.db.QueryRow(`SELECT tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&hash, &block, &height); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, status := range []string{"missing_receipt", "canonical"} {
		observation := CanonicalConfirmationAudit2937{ClaimID: id, TxHash: hash, RecordedBlockHash: block, RecordedBlockNumber: height + 1, Status: status}
		if err := s.PersistCanonicalAudit2940(ctx, []CanonicalConfirmationAudit2937{observation}); err == nil {
			t.Fatalf("accepted stale %s", status)
		}
	}
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM reconciliation_confirmations WHERE claim_id=?`, id).Scan(&n); err != nil || n != 1 {
		t.Fatalf("stale observation persisted: %d %v", n, err)
	}
}
