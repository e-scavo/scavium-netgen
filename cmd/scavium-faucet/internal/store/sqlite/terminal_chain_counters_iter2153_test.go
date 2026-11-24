package sqlite

import (
	"context"
	"fmt"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2153: a direct terminal write must not erase or preserve corrupt
// persisted chain counters that the pending watcher inventory already rejects.
// Every rejection must roll back both the request and transaction statuses.
// Iter2154: keep the adversarial input table populated; an empty table makes
// this test silently pass without exercising any of the 24 intended routes.
func TestTerminal2153RejectsCorruptPersistedChainCounters(t *testing.T) {
	for _, field := range []string{"block_number", "gas_used"} {
		for _, testValue := range []struct {
			name  string
			value any
		}{
			{name: "negative", value: int64(-1)},
			{name: "text", value: "invalid"},
			{name: "blob", value: []byte{0x31}},
		} {
			for _, route := range []string{"observed-confirm", "observed-fail", "legacy-confirm", "legacy-fail"} {
				t.Run(fmt.Sprintf("%s/%s/%s", field, testValue.name, route), func(t *testing.T) {
					s := openTempStore(t)
					defer s.Close()
					id := "invalid-counters-2153"
					makeSentClaim624(t, s, id)
					var hash string
					if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
						t.Fatal(err)
					}
					if _, err := s.db.Exec(`UPDATE transactions SET `+field+`=? WHERE request_id=?`, testValue.value, id); err != nil {
						t.Fatal(err)
					}
					ctx := context.Background()
					var err error
					switch route {
					case "observed-confirm":
						err = s.ConfirmObservedTransaction642(ctx, id, common.HexToHash(hash), 10, 21000)
					case "observed-fail":
						err = s.FailObservedTransaction642(ctx, id, common.HexToHash(hash), "reverted")
					case "legacy-confirm":
						err = s.ConfirmTransaction(ctx, id, 10, 21000)
					case "legacy-fail":
						err = s.FailTransaction(ctx, id, "reverted")
					}
					if err == nil {
						t.Fatal("terminal transition accepted corrupt persisted chain counter")
					}
					var claimStatus, txStatus string
					if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&claimStatus); err != nil {
						t.Fatal(err)
					}
					if err := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=?`, id).Scan(&txStatus); err != nil {
						t.Fatal(err)
					}
					if claimStatus != "sent" || txStatus != "sent" {
						t.Fatalf("partial terminal transition: claim=%q tx=%q", claimStatus, txStatus)
					}
				})
			}
		}
	}
}
