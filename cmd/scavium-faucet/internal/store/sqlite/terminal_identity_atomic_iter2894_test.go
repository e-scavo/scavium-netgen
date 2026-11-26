package sqlite

import (
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// Iter2894-2896: terminal writes must not silently change the payout identity,
// transaction hash, timestamps or failure reason through AFTER triggers.
func TestTerminal2894RejectsTamperingAcrossEntrypoints(t *testing.T) {
	actions := []string{"observed_confirm", "observed_fail", "legacy_confirm", "legacy_fail"}
	fields := []string{"address", "amount_wei", "signed_payout_reservation_version", "tx_hash", "request_updated_at", "transaction_updated_at", "reason"}
	for _, action := range actions {
		for _, field := range fields {
			if field == "reason" && (action == "observed_confirm" || action == "legacy_confirm") {
				continue
			}
			t.Run(action+"/"+field, func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				id := "terminal-identity-2894"
				makeSentClaim624(t, s, id)
				var raw string
				if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&raw); err != nil {
					t.Fatal(err)
				}
				hash := common.HexToHash(raw)
				table, assignment := "requests", "address='0x1111111111111111111111111111111111111111'"
				switch field {
				case "amount_wei":
					assignment = "amount_wei='999'"
				case "signed_payout_reservation_version":
					assignment = "signed_payout_reservation_version=7"
				case "tx_hash":
					table, assignment = "transactions", "tx_hash='0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'"
				case "request_updated_at":
					assignment = "updated_at='2020-01-01T00:00:00Z'"
				case "transaction_updated_at":
					table, assignment = "transactions", "updated_at='2020-01-01T00:00:00Z'"
				case "reason":
					assignment = "reason='tampered'"
				}
				terminalStatus := "confirmed"
				if action == "observed_fail" || action == "legacy_fail" {
					terminalStatus = "failed"
				}
				key := "id"
				if table == "transactions" {
					key = "request_id"
				}
				trigger := fmt.Sprintf(`CREATE TRIGGER corrupt_terminal_2894 AFTER UPDATE OF status ON %s WHEN NEW.status='%s' BEGIN UPDATE %s SET %s WHERE %s=NEW.%s; END`, table, terminalStatus, table, assignment, key, key)
				if _, err := s.db.Exec(trigger); err != nil {
					t.Fatal(err)
				}
				var err error
				switch action {
				case "observed_confirm":
					err = s.ConfirmObservedTransaction642(context.Background(), id, hash, 100, 21000)
				case "observed_fail":
					err = s.FailObservedTransaction642(context.Background(), id, hash, "reverted")
				case "legacy_confirm":
					err = s.ConfirmTransaction(context.Background(), id, 100, 21000)
				case "legacy_fail":
					err = s.FailTransaction(context.Background(), id, "reverted")
				}
				if err == nil {
					t.Fatal("terminal tampering committed")
				}
				for _, tbl := range []string{"requests", "transactions"} {
					k := "id"
					if tbl == "transactions" {
						k = "request_id"
					}
					var status string
					if err := s.db.QueryRow(fmt.Sprintf(`SELECT status FROM %s WHERE %s=?`, tbl, k), id).Scan(&status); err != nil {
						t.Fatal(err)
					}
					if status != "sent" {
						t.Fatalf("partial terminal commit %s=%s", tbl, status)
					}
				}
				if _, err := s.db.Exec(`DROP TRIGGER corrupt_terminal_2894`); err != nil {
					t.Fatal(err)
				}
				switch action {
				case "observed_confirm":
					err = s.ConfirmObservedTransaction642(context.Background(), id, hash, 100, 21000)
				case "observed_fail":
					err = s.FailObservedTransaction642(context.Background(), id, hash, "reverted")
				case "legacy_confirm":
					err = s.ConfirmTransaction(context.Background(), id, 100, 21000)
				case "legacy_fail":
					err = s.FailTransaction(context.Background(), id, "reverted")
				}
				if err != nil {
					t.Fatalf("valid retry rejected: %v", err)
				}
			})
		}
	}
}
