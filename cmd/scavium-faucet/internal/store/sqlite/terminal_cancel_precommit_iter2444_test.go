package sqlite

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2444-2446: all terminal entrypoints must roll back BOTH rows if
// cancellation arrives after the durable postconditions and before commit.
func TestTerminal2444CanceledPrecommitRollbackAndRecovery(t *testing.T) {
	for _, observed := range []bool{false, true} {
		for _, confirmed := range []bool{false, true} {
			t.Run(fmt.Sprintf("observed=%v/confirmed=%v", observed, confirmed), func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				id := "terminal-cancel-2444"
				makeSentClaim624(t, s, id)
				var raw string
				if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&raw); err != nil {
					t.Fatal(err)
				}
				hash := common.HexToHash(raw)
				apply := func(ctx context.Context) error {
					if observed {
						if confirmed {
							return s.ConfirmObservedTransaction642(ctx, id, hash, 100, 21000)
						}
						return s.FailObservedTransaction642(ctx, id, hash, "reverted")
					}
					if confirmed {
						return s.ConfirmTransaction(ctx, id, 100, 21000)
					}
					return s.FailTransaction(ctx, id, "reverted")
				}
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				reached := false
				checkpoint := context.WithValue(ctx, terminalPrecommitCheckpointKey2444{}, func() { reached = true; cancel() })
				err := apply(checkpoint)
				if !reached || !errors.Is(err, context.Canceled) {
					t.Fatalf("checkpoint=%v err=%v", reached, err)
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
						t.Fatalf("partial terminal commit %s=%q", table, status)
					}
				}
				if err := apply(context.Background()); err != nil {
					t.Fatalf("successor terminal transition: %v", err)
				}
				expected := "failed"
				if confirmed {
					expected = "confirmed"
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
					if status != expected {
						t.Fatalf("successor %s=%q want %q", table, status, expected)
					}
				}
			})
		}
	}
}
