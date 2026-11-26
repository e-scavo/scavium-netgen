package sqlite

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

// Iter2890-2892: an AFTER trigger can preserve the expected terminal status
// while rewriting the canonical receipt evidence. Both rows must roll back.
func TestObserved2890ReceiptEvidenceCannotBeRewritten(t *testing.T) {
	for _, action := range []string{"confirm", "revert"} {
		for _, field := range []string{"tx_hash", "block_number", "gas_used"} {
			if action == "revert" && field != "tx_hash" {
				continue
			}
			t.Run(action+"/"+field, func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				id := "observed-evidence-2890"
				makeSentClaim624(t, s, id)
				var raw string
				if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&raw); err != nil {
					t.Fatal(err)
				}
				hash := common.HexToHash(raw)
				value := "'0x" + strings.Repeat("a", 64) + "'"
				if field != "tx_hash" {
					value = "999"
				}
				trigger := fmt.Sprintf(`CREATE TRIGGER corrupt_receipt_2890 AFTER UPDATE OF status ON transactions WHEN NEW.status='%s' BEGIN UPDATE transactions SET %s=%s WHERE request_id=NEW.request_id; END`, map[bool]string{true: "confirmed", false: "failed"}[action == "confirm"], field, value)
				if _, err := s.db.Exec(trigger); err != nil {
					t.Fatal(err)
				}
				var err error
				if action == "confirm" {
					err = s.ConfirmObservedTransaction642(context.Background(), id, hash, 100, 21000)
				} else {
					err = s.FailObservedTransaction642(context.Background(), id, hash, "reverted")
				}
				if err == nil {
					t.Fatal("accepted altered canonical receipt")
				}
				for _, table := range []string{"requests", "transactions"} {
					key := "id"
					if table == "transactions" {
						key = "request_id"
					}
					var status string
					if e := s.db.QueryRow(fmt.Sprintf(`SELECT status FROM %s WHERE %s=?`, table, key), id).Scan(&status); e != nil {
						t.Fatal(e)
					}
					if status != "sent" {
						t.Fatalf("partial commit %s: %s", table, status)
					}
				}
				if _, err := s.db.Exec(`DROP TRIGGER corrupt_receipt_2890`); err != nil {
					t.Fatal(err)
				}
				if action == "confirm" {
					err = s.ConfirmObservedTransaction642(context.Background(), id, hash, 100, 21000)
				} else {
					err = s.FailObservedTransaction642(context.Background(), id, hash, "reverted")
				}
				if err != nil {
					t.Fatalf("legitimate retry failed: %v", err)
				}
			})
		}
	}
}

// Iter2893: the historical non-observed terminal entrypoint must not commit
// rewritten block/gas evidence, even if both statuses look confirmed.
func TestLegacy2893ConfirmedReceiptCountersCannotBeRewritten(t *testing.T) {
	for _, field := range []string{"block_number", "gas_used"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "legacy-counter-2893"
			makeSentClaim624(t, s, id)
			trigger := fmt.Sprintf(`CREATE TRIGGER corrupt_legacy_counter_2893 AFTER UPDATE OF status ON transactions WHEN NEW.status='confirmed' BEGIN UPDATE transactions SET %s=999 WHERE request_id=NEW.request_id; END`, field)
			if _, err := s.db.Exec(trigger); err != nil {
				t.Fatal(err)
			}
			if err := s.ConfirmTransaction(context.Background(), id, 100, 21000); err == nil {
				t.Fatal("accepted rewritten counters")
			}
			var status string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sent" {
				t.Fatalf("request partially committed: %s", status)
			}
			if _, err := s.db.Exec(`DROP TRIGGER corrupt_legacy_counter_2893`); err != nil {
				t.Fatal(err)
			}
			if err := s.ConfirmTransaction(context.Background(), id, 100, 21000); err != nil {
				t.Fatalf("valid retry: %v", err)
			}
		})
	}
}
