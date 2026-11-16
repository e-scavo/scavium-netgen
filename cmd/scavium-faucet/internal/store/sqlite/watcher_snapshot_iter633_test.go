package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestWatcher633RejectsMalformedHashOutsidePage(t *testing.T) {
	for _, tc := range []struct{ name, hash string }{
		{"short", "0x1234"},
		{"nonhex", "0x" + strings.Repeat("g", 64)},
		{"zero", "0x" + strings.Repeat("0", 64)},
		{"missing-prefix", strings.Repeat("a", 64)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "first-633")
			makeSentClaim624(t, s, "second-633")
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, tc.hash, "second-633"); err != nil {
				t.Fatal(err)
			}
			pending, err := s.ListPendingTransactions(context.Background(), 1)
			if err == nil || len(pending) != 0 || !strings.Contains(err.Error(), "second-633") {
				t.Fatalf("malformed hash outside page accepted: pending=%v err=%v", pending, err)
			}
		})
	}
}

func TestWatcher633ValidSnapshotAndCaseInsensitiveHash(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "first-633")
	hash := common.HexToHash("0xabcd").Hex()
	if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, strings.ToLower(hash), "first-633"); err != nil {
		t.Fatal(err)
	}
	pending, err := s.ListPendingTransactions(context.Background(), 1)
	if err != nil || len(pending) != 1 || pending[0].TxHash != common.HexToHash("0xabcd") {
		t.Fatalf("valid snapshot rejected: pending=%v err=%v", pending, err)
	}
}
