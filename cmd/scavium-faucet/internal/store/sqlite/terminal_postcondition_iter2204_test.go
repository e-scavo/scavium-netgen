package sqlite

import (
	"context"
	"fmt"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2204-2207: exercise both terminal entrypoints, both receipt outcomes,
// and both AFTER-trigger rollback targets. No chain RPC is used.
func TestTerminal2204AfterTriggerRollbackAndRetry(t *testing.T) {
	for _, observed := range []bool{true, false} {
		for _, confirmed := range []bool{true, false} {
			for _, target := range []string{"requests", "transactions"} {
				name := fmt.Sprintf("observed=%v/confirmed=%v/target=%s", observed, confirmed, target)
				t.Run(name, func(t *testing.T) {
					s := openTempStore(t)
					defer s.Close()
					id := "terminal-postcondition-2204"
					makeSentClaim624(t, s, id)
					var hashRaw string
					if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hashRaw); err != nil {
						t.Fatal(err)
					}
					hash := common.HexToHash(hashRaw)
					terminal := "failed"
					if confirmed {
						terminal = "confirmed"
					}
					sql := fmt.Sprintf(`CREATE TRIGGER undo_terminal_2204 AFTER UPDATE OF status ON %s WHEN NEW.status='%s' BEGIN UPDATE %s SET status='sent' WHERE %s=NEW.%s; END`, target, terminal, target, map[bool]string{true: "id", false: "request_id"}[target == "requests"], map[bool]string{true: "id", false: "request_id"}[target == "requests"])
					if _, err := s.db.Exec(sql); err != nil {
						t.Fatal(err)
					}
					apply := func() error {
						if observed {
							if confirmed {
								return s.ConfirmObservedTransaction642(context.Background(), id, hash, 100, 21000)
							}
							return s.FailObservedTransaction642(context.Background(), id, hash, "reverted")
						}
						if confirmed {
							return s.ConfirmTransaction(context.Background(), id, 100, 21000)
						}
						return s.FailTransaction(context.Background(), id, "reverted")
					}
					if err := apply(); err == nil {
						t.Fatal("accepted silently reverted terminal transition")
					}
					for _, table := range []string{"requests", "transactions"} {
						key := "id"
						if table == "transactions" {
							key = "request_id"
						}
						var status string
						if err := s.db.QueryRow(fmt.Sprintf("SELECT status FROM %s WHERE %s=?", table, key), id).Scan(&status); err != nil {
							t.Fatal(err)
						}
						if status != "sent" {
							t.Fatalf("partial commit %s=%q", table, status)
						}
					}
					if _, err := s.db.Exec(`DROP TRIGGER undo_terminal_2204`); err != nil {
						t.Fatal(err)
					}
					if err := apply(); err != nil {
						t.Fatalf("retry after removing fault: %v", err)
					}
				})
			}
		}
	}
}
