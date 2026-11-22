package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter1689: public terminal entrypoints must fail closed, never panic, when
// invoked with an uninitialized store or a nil/cancelled context.
func TestTerminal1689RejectsInvalidCallers(t *testing.T) {
	hash := common.HexToHash("0xabc123")
	cases := []struct {
		name string
		call func(*Store, context.Context) error
	}{
		{"observed_confirm", func(s *Store, ctx context.Context) error {
			return s.ConfirmObservedTransaction642(ctx, "missing", hash, 1, 1)
		}},
		{"observed_fail", func(s *Store, ctx context.Context) error {
			return s.FailObservedTransaction642(ctx, "missing", hash, "reverted")
		}},
		{"legacy_confirm", func(s *Store, ctx context.Context) error { return s.ConfirmTransaction(ctx, "missing", 1, 1) }},
		{"legacy_fail", func(s *Store, ctx context.Context) error { return s.FailTransaction(ctx, "missing", "reverted") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			cancelled, cancel := context.WithCancel(context.Background())
			cancel()
			for _, scenario := range []struct {
				name  string
				store *Store
				ctx   context.Context
			}{
				{"nil_store", nil, context.Background()},
				{"zero_store", &Store{}, context.Background()},
				{"nil_context", s, nil},
				{"cancelled_context", s, cancelled},
			} {
				t.Run(scenario.name, func(t *testing.T) {
					if err := tc.call(scenario.store, scenario.ctx); err == nil {
						t.Fatal("invalid caller accepted")
					}
				})
			}
		})
	}
}

// Iter1690: cancellation must leave an existing sent payment untouched, not
// merely return an error for a missing claim.
func TestTerminal1690CancelledContextPreservesSentPayment(t *testing.T) {
	for _, action := range []string{"observed_confirm", "observed_fail", "legacy_confirm", "legacy_fail"} {
		t.Run(action, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "terminal-cancel-1690")
			var hashText string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, "terminal-cancel-1690").Scan(&hashText); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			var err error
			switch action {
			case "observed_confirm":
				err = s.ConfirmObservedTransaction642(ctx, "terminal-cancel-1690", common.HexToHash(hashText), 1, 1)
			case "observed_fail":
				err = s.FailObservedTransaction642(ctx, "terminal-cancel-1690", common.HexToHash(hashText), "reverted")
			case "legacy_confirm":
				err = s.ConfirmTransaction(ctx, "terminal-cancel-1690", 1, 1)
			case "legacy_fail":
				err = s.FailTransaction(ctx, "terminal-cancel-1690", "reverted")
			}
			if err == nil {
				t.Fatal("cancelled terminal mutation accepted")
			}
			var claimStatus, txStatus string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, "terminal-cancel-1690").Scan(&claimStatus); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=?`, "terminal-cancel-1690").Scan(&txStatus); err != nil {
				t.Fatal(err)
			}
			if claimStatus != "sent" || txStatus != "sent" {
				t.Fatalf("cancelled terminal mutation changed request=%s transaction=%s", claimStatus, txStatus)
			}
		})
	}
}
