package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// A stale or manually corrupted DB can contain a second historical transaction
// for a sent request. The watcher must not finalize one row and leave another.
func TestWatcher645RejectsExtraTransactionOnTerminalTransition(t *testing.T) {
	for _, action := range []string{"observed-confirm", "observed-revert", "legacy-confirm", "legacy-revert"} {
		t.Run(action, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "two-transactions.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "extra-645")
			// The second row is already failed, so a count restricted to sent
			// would incorrectly accept the terminal transition.
			_, err = s.db.Exec(`INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) SELECT request_id, ?,from_address,to_address,value_wei,'failed',created_at,updated_at FROM transactions WHERE request_id=?`, common.HexToHash("0xdef456").Hex(), "extra-645")
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			var persisted string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=? AND status='sent'`, "extra-645").Scan(&persisted); err != nil {
				t.Fatal(err)
			}
			hash := common.HexToHash(persisted)
			switch action {
			case "observed-confirm":
				err = s.ConfirmObservedTransaction642(context.Background(), "extra-645", hash, 101, 21000)
			case "observed-revert":
				err = s.FailObservedTransaction642(context.Background(), "extra-645", hash, "reverted")
			case "legacy-confirm":
				err = s.ConfirmTransaction(context.Background(), "extra-645", 101, 21000)
			case "legacy-revert":
				err = s.FailTransaction(context.Background(), "extra-645", "reverted")
			}
			if err == nil || !strings.Contains(err.Error(), "exactly one") {
				t.Fatalf("expected duplicate-history rejection, got %v", err)
			}
			var requestStatus, sentStatus string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, "extra-645").Scan(&requestStatus); err != nil {
				t.Fatal(err)
			}
			if err := s.db.QueryRow(`SELECT status FROM transactions WHERE request_id=? AND tx_hash=?`, "extra-645", hash.Hex()).Scan(&sentStatus); err != nil {
				t.Fatal(err)
			}
			if requestStatus != string(domain.ClaimStatusSent) || sentStatus != string(domain.ClaimStatusSent) {
				t.Fatalf("partial terminal transition: request=%s transaction=%s", requestStatus, sentStatus)
			}
		})
	}
}
