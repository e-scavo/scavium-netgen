package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestWatcher642ObservedHashFenceSurvivesRestart(t *testing.T) {
	for _, action := range []string{"confirm", "revert"} {
		t.Run(action, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "observed.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "observed-642")
			observed := common.HexToHash("0xabc123")
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			// Change the authoritative transaction after the watcher has read its hash.
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, common.HexToHash("0xdef456").Hex(), "observed-642"); err != nil {
				t.Fatal(err)
			}
			if action == "confirm" {
				err = s.ConfirmObservedTransaction642(context.Background(), "observed-642", observed, 100, 21000)
			} else {
				err = s.FailObservedTransaction642(context.Background(), "observed-642", observed, "reverted")
			}
			if err == nil || !strings.Contains(err.Error(), "observed receipt hash") {
				t.Fatalf("expected stale receipt rejection: %v", err)
			}
			var status string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, "observed-642").Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != string(domain.ClaimStatusSent) {
				t.Fatalf("unexpected terminal state %s", status)
			}
		})
	}
}

func TestWatcher642MatchingObservedHash(t *testing.T) {
	for _, action := range []string{"confirm", "revert"} {
		t.Run(action, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "matching-642")
			var persisted string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, "matching-642").Scan(&persisted); err != nil {
				t.Fatal(err)
			}
			hash := common.HexToHash(persisted)
			var err error
			if action == "confirm" {
				err = s.ConfirmObservedTransaction642(context.Background(), "matching-642", hash, 100, 21000)
			} else {
				err = s.FailObservedTransaction642(context.Background(), "matching-642", hash, "reverted")
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
