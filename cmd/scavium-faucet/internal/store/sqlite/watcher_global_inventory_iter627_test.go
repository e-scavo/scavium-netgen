package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iteration 626: corrupted sent evidence must be detected even if the
// inconsistent claim falls outside the watcher's current LIMIT page.
func TestWatcher627GlobalSentInventoryRejectsMissingOrDuplicateEvidence(t *testing.T) {
	for _, scenario := range []string{"missing", "duplicate", "wrong-status"} {
		t.Run(scenario, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "healthy-627")
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='healthy-627'`, common.HexToHash("0x123456").Hex()); err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "corrupt-627")
			switch scenario {
			case "missing":
				if _, err := s.db.Exec(`DELETE FROM transactions WHERE request_id='corrupt-627'`); err != nil {
					t.Fatal(err)
				}
			case "duplicate":
				if _, err := s.db.Exec(`INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) SELECT request_id, ?,from_address,to_address,value_wei,status,created_at,updated_at FROM transactions WHERE request_id='corrupt-627'`, common.HexToHash("0x987654").Hex()); err != nil {
					t.Fatal(err)
				}
			case "wrong-status":
				if _, err := s.db.Exec(`UPDATE transactions SET status='failed' WHERE request_id='corrupt-627'`); err != nil {
					t.Fatal(err)
				}
			}
			pending, err := s.ListPendingTransactions(context.Background(), 1)
			if err == nil || len(pending) != 0 || !strings.Contains(err.Error(), "corrupt-627") {
				t.Fatalf("expected global fail-stop, pending=%v err=%v", pending, err)
			}
		})
	}
}

func TestWatcher627GlobalSentInventoryAcceptsValidPage(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "healthy-627")
	pending, err := s.ListPendingTransactions(context.Background(), 1)
	if err != nil || len(pending) != 1 || pending[0].ClaimID != "healthy-627" {
		t.Fatalf("pending=%v err=%v", pending, err)
	}
}
