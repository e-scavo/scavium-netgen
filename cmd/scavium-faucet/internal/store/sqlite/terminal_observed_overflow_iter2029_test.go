package sqlite

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2029: receipt-bound terminal writes must enforce the same signed SQLite
// integer bounds as the legacy terminal API, without touching either row.
func TestObservedTerminalRejectsUnsignedOverflowIter2029(t *testing.T) {
	for _, tc := range []struct {
		name       string
		block, gas uint64
	}{
		{"block", uint64(math.MaxInt64) + 1, 21000},
		{"gas", 100, uint64(math.MaxInt64) + 1},
		{"both", ^uint64(0), ^uint64(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "overflow-observed-2029"
			makeSentClaim624(t, s, id)
			var hash string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			err := s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), tc.block, tc.gas)
			if err == nil || !strings.Contains(err.Error(), "exceeds SQLite int64") {
				t.Fatalf("expected overflow rejection: %v", err)
			}
			var requestStatus, transactionStatus string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&requestStatus); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=?`, id).Scan(&transactionStatus); err != nil {
				t.Fatal(err)
			}
			if requestStatus != "sent" || transactionStatus != "sent" {
				t.Fatalf("overflow changed state: request=%s transaction=%s", requestStatus, transactionStatus)
			}
			if err := s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 100, 21000); err != nil {
				t.Fatalf("valid retry after rejection: %v", err)
			}
		})
	}
}
