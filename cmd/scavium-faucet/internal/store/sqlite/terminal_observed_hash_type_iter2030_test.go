package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2030: an ASCII-equivalent BLOB is not valid persisted receipt evidence.
func TestObservedTerminalRejectsBlobHashIter2030(t *testing.T) {
	for _, action := range []string{"confirm", "revert"} {
		t.Run(action, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "blob-observed-2030"
			makeSentClaim624(t, s, id)
			var hash string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, id).Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=CAST(? AS BLOB) WHERE request_id=?`, hash, id); err != nil {
				t.Fatal(err)
			}
			var err error
			if action == "confirm" {
				err = s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 100, 21000)
			} else {
				err = s.FailObservedTransaction642(context.Background(), id, common.HexToHash(hash), "reverted")
			}
			if err == nil || !strings.Contains(err.Error(), "observed receipt hash") {
				t.Fatalf("expected BLOB rejection: %v", err)
			}
			var status string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sent" {
				t.Fatalf("request mutated on BLOB hash: %s", status)
			}
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash, id); err != nil {
				t.Fatal(err)
			}
			if action == "confirm" {
				err = s.ConfirmObservedTransaction642(context.Background(), id, common.HexToHash(hash), 100, 21000)
			} else {
				err = s.FailObservedTransaction642(context.Background(), id, common.HexToHash(hash), "reverted")
			}
			if err != nil {
				t.Fatalf("repaired hash rejected: %v", err)
			}
		})
	}
}
