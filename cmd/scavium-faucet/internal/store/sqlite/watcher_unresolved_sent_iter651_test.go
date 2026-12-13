package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Iteration 651: unresolved signed evidence is a hard stop even when the
// journal hash matches and the affected claim is beyond the requested page.
func TestWatcher651UnresolvedSentJournalAcrossRestart(t *testing.T) {
	for _, resolved := range []bool{false, true} {
		name := "unresolved"
		if resolved {
			name = "resolved"
		}
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "journal.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "first-651")
			if _, err = s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, common.HexToHash("0xdef456").Hex(), "first-651"); err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "second-651")
			hash, signed, sender := signedFixture93(t, 7)
			if _, err = s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='second-651'`, hash.Hex()); err != nil {
				t.Fatal(err)
			}
			var resolvedAt interface{}
			if resolved {
				resolvedAt = "2026-01-01T00:00:01Z"
			}
			if _, err = s.db.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,?,?,?,31337,'2026-01-01T00:00:00Z')`, "second-651", hash.Hex(), signed, 7, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if resolved {
				if _, err = s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id='second-651'`, resolvedAt); err != nil {
					t.Fatal(err)
				}
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			_, err = s.ListPendingTransactions(context.Background(), 1)
			if !resolved && !errors.Is(err, ErrUnresolvedSignedTransaction) {
				t.Fatalf("expected unresolved journal fail stop: %v", err)
			}
			if resolved && err != nil {
				t.Fatalf("resolved journal must pass: %v", err)
			}
			if !resolved {
				for _, action := range []string{"observed-confirm", "observed-revert", "legacy-confirm", "legacy-revert"} {
					switch action {
					case "observed-confirm":
						err = s.ConfirmObservedTransaction642(context.Background(), "second-651", hash, 99, 21000)
					case "observed-revert":
						err = s.FailObservedTransaction642(context.Background(), "second-651", hash, "reverted")
					case "legacy-confirm":
						err = s.ConfirmTransaction(context.Background(), "second-651", 99, 21000)
					case "legacy-revert":
						err = s.FailTransaction(context.Background(), "second-651", "reverted")
					}
					if !errors.Is(err, ErrUnresolvedSignedTransaction) {
						t.Fatalf("%s should reject unresolved journal: %v", action, err)
					}
					var status string
					if err = s.db.QueryRow(`SELECT status FROM requests WHERE id='second-651'`).Scan(&status); err != nil {
						t.Fatal(err)
					}
					if status != string(domain.ClaimStatusSent) {
						t.Fatalf("%s mutated request: %s", action, status)
					}
				}
			}
		})
	}
}
