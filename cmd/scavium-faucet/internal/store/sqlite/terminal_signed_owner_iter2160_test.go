package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2160-2161: terminal APIs can be called without watcher inventory.
// A legacy sent transaction must not settle using a hash reserved by a
// different signed journal, even if that journal has no transaction row.
// Both TEXT and historically coerced BLOB encodings are covered.
func TestTerminal2160RejectsForeignSignedJournalOwner(t *testing.T) {
	for _, storage := range []string{"text", "blob"} {
		for _, resolved := range []bool{false, true} {
			for _, route := range []string{"observed-confirm", "observed-fail", "legacy-confirm", "legacy-fail"} {
				t.Run(storage+"/"+route+"/"+map[bool]string{false: "pending", true: "resolved"}[resolved], func(t *testing.T) {
					s := openTempStore(t)
					defer s.Close()
					ctx := context.Background()
					const candidate = "legacy-sent-2160"
					makeSentClaim624(t, s, candidate)
					var hash string
					if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM transactions WHERE request_id=?`, candidate).Scan(&hash); err != nil {
						t.Fatal(err)
					}
					signedHash, signed, sender := signedFixture93(t, 17)
					const owner = "journal-owner-2160"
					if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, owner, common.HexToAddress("0x1234").Hex()); err != nil {
						t.Fatal(err)
					}
					if err := s.PrepareSignedTransaction(ctx, owner, signedHash, signed, 17, sender, 31337); err != nil {
						t.Fatal(err)
					}
					stored := any("0x" + strings.ToUpper(hash[2:]))
					if storage == "blob" {
						stored = []byte("0x" + strings.ToUpper(hash[2:]))
					}
					var resolvedValue any
					if resolved {
						resolvedValue = time.Now().UTC().Format(time.RFC3339Nano)
					}
					if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET tx_hash=?,resolved_at=? WHERE claim_id=?`, stored, resolvedValue, owner); err != nil {
						t.Fatal(err)
					}
					var err error
					switch route {
					case "observed-confirm":
						err = s.ConfirmObservedTransaction642(ctx, candidate, common.HexToHash(hash), 10, 21000)
					case "observed-fail":
						err = s.FailObservedTransaction642(ctx, candidate, common.HexToHash(hash), "reverted")
					case "legacy-confirm":
						err = s.ConfirmTransaction(ctx, candidate, 10, 21000)
					case "legacy-fail":
						err = s.FailTransaction(ctx, candidate, "reverted")
					}
					if err == nil {
						t.Fatal("terminal transition stole another claim's signed payment")
					}
					var claimStatus, txStatus string
					if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, candidate).Scan(&claimStatus); err != nil {
						t.Fatal(err)
					}
					if err := s.db.QueryRowContext(ctx, `SELECT status FROM transactions WHERE request_id=?`, candidate).Scan(&txStatus); err != nil {
						t.Fatal(err)
					}
					if claimStatus != "sent" || txStatus != "sent" {
						t.Fatalf("partial terminal transition: %s/%s", claimStatus, txStatus)
					}
				})
			}
		}
	}
}
