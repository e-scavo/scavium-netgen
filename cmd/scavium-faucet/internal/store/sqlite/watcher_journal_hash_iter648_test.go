package sqlite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Iterations 646-648: malformed journal evidence must not be accepted just
// because it matches a corrupted transaction hash or sits beyond page one.
func TestWatcher648RejectsMalformedJournalBeyondPageAndAfterRestart(t *testing.T) {
	for _, bad := range []string{"0x1234", "0x" + strings.Repeat("z", 64), "0x" + strings.Repeat("0", 64)} {
		t.Run(bad[:min(10, len(bad))], func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "journal.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "first-648")
			// Different valid hash to avoid the cross-page duplicate-hash guard.
			if _, err = s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, common.HexToHash("0xdef456").Hex(), "first-648"); err != nil {
				t.Fatal(err)
			}
			makeSentClaim624(t, s, "second-648")
			if _, err = s.db.Exec(`INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,?,31337,'2026-01-01T00:00:00Z',NULL)`, "second-648", bad, common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266").Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err = s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id='second-648'`); err != nil {
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if _, err = s.ListPendingTransactions(context.Background(), 1); err == nil || !strings.Contains(err.Error(), "invalid signed journal hash") {
				t.Fatalf("expected malformed journal fail-stop, got %v", err)
			}
			if err = s.ConfirmObservedTransaction642(context.Background(), "second-648", common.HexToHash("0xabc123"), 100, 21000); err == nil {
				t.Fatal("terminal transition accepted malformed journal")
			}
			var status string
			if err = s.db.QueryRow(`SELECT status FROM requests WHERE id='second-648'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != string(domain.ClaimStatusSent) {
				t.Fatalf("rollback failed: %s", status)
			}
		})
	}
}

func TestWatcher648ValidJournalStillConfirms(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "valid-648")
	hash, signed, sender := signedFixture93(t, 7)
	if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, hash.Hex(), "valid-648"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,31337,'2026-01-01T00:00:00Z',NULL)`, "valid-648", strings.ToLower(hash.Hex()), signed, 7, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:01Z' WHERE claim_id='valid-648'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListPendingTransactions(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	if err := s.ConfirmObservedTransaction642(context.Background(), "valid-648", hash, 100, 21000); err != nil {
		t.Fatal(err)
	}
}
