package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Iterations 658-660: inventory and terminal guards must not accept timestamps
// that are TEXT but cannot represent a time. Test persisted evidence after restart.
func TestWatcher660RejectsMalformedJournalTimesAfterRestart(t *testing.T) {
	for _, tc := range []struct{ name, field, value string }{
		{"empty prepared", "prepared_at", ""},
		{"nonsense prepared", "prepared_at", "not-a-time"},
		{"empty resolved", "resolved_at", ""},
		{"nonsense resolved", "resolved_at", "not-a-time"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "temporal.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "healthy-660")
			if _, err = s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id='healthy-660'`, common.HexToHash("0x987654").Hex()); err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "bad-660")
			hash := common.HexToHash("0xabc123").Hex()
			if _, err = s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash, "bad-660"); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES(?,?,x'01',1,?,31337,'2026-01-01T00:00:00Z',NULL)`, "bad-660", hash, common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266").Hex()); err != nil {
				t.Fatal(err)
			}
			// Current versioned journals reject malformed temporal writes at
			// the storage boundary; legacy restart rejection is a fallback.
			if tc.field == "resolved_at" {
				if _, err = s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id='bad-660'`); err != nil {
					t.Fatal(err)
				}
			}
			if _, err = s.db.Exec(`UPDATE signed_transaction_attempts SET `+tc.field+`=? WHERE claim_id='bad-660'`, tc.value); err != nil {
				var stored string
				if scanErr := s.db.QueryRow(`SELECT ` + tc.field + ` FROM signed_transaction_attempts WHERE claim_id='bad-660'`).Scan(&stored); scanErr != nil {
					t.Fatal(scanErr)
				}
				if stored == tc.value {
					t.Fatalf("rejected malformed timestamp persisted: %q", stored)
				}
				if closeErr := s.Close(); closeErr != nil {
					t.Fatal(closeErr)
				}
				reopened, openErr := Open(path)
				if openErr != nil {
					t.Fatal(openErr)
				}
				defer reopened.Close()
				if scanErr := reopened.db.QueryRow(`SELECT ` + tc.field + ` FROM signed_transaction_attempts WHERE claim_id='bad-660'`).Scan(&stored); scanErr != nil {
					t.Fatal(scanErr)
				}
				if stored == tc.value {
					t.Fatalf("malformed timestamp persisted after restart: %q", stored)
				}
				return
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if page, err := s.ListPendingTransactions(context.Background(), 1); err == nil || len(page) != 0 {
				t.Fatalf("invalid timestamp accepted in inventory: %v %v", page, err)
			}
			for _, action := range []string{"observed-confirm", "observed-revert", "legacy-confirm", "legacy-revert"} {
				switch action {
				case "observed-confirm":
					err = s.ConfirmObservedTransaction642(context.Background(), "bad-660", common.HexToHash("0xabc123"), 100, 21000)
				case "observed-revert":
					err = s.FailObservedTransaction642(context.Background(), "bad-660", common.HexToHash("0xabc123"), "reverted")
				case "legacy-confirm":
					err = s.ConfirmTransaction(context.Background(), "bad-660", 100, 21000)
				case "legacy-revert":
					err = s.FailTransaction(context.Background(), "bad-660", "reverted")
				}
				if err == nil || !strings.Contains(err.Error(), "metadata") {
					t.Fatalf("%s accepted malformed timestamp: %v", action, err)
				}
				var status string
				if err = s.db.QueryRow(`SELECT status FROM requests WHERE id='bad-660'`).Scan(&status); err != nil {
					t.Fatal(err)
				}
				if status != string(domain.ClaimStatusSent) {
					t.Fatalf("%s changed status to %s", action, status)
				}
			}
		})
	}
}

// An orphaned sent transaction whose parent request has NULL status must not
// bypass SQL's three-valued logic in the inventory check.
func TestWatcher660RejectsNullStatusOrphanAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orphan.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	makeSentClaim624(t, s, "orphan-660")
	if _, err = s.db.Exec(`UPDATE requests SET status=NULL WHERE id='orphan-660'`); err != nil {
		// A NOT NULL constraint is an equally valid fail-closed defense.
		var status string
		if scanErr := s.db.QueryRow(`SELECT status FROM requests WHERE id='orphan-660'`).Scan(&status); scanErr != nil {
			t.Fatal(scanErr)
		}
		if status != string(domain.ClaimStatusSent) {
			t.Fatalf("rejected NULL update changed request status to %q: %v", status, err)
		}
		return
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.ListPendingTransactions(context.Background(), 1); err == nil || !strings.Contains(err.Error(), "orphan-660") {
		t.Fatalf("orphan accepted: %v", err)
	}
}
