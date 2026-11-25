package sqlite

import (
	"context"
	"crypto/sha256"
	"math/big"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func makeSentClaim624(t *testing.T, s *Store, id string) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueBatch(ctx, 1); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	unique := sha256.Sum256([]byte("watcher-test-" + id))
	tx := domain.Transaction{Hash: common.BytesToHash(unique[:]), From: common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"), To: common.HexToAddress("0x52908400098527886E0F7030069857D2E4169EE7"), ValueWei: big.NewInt(42), Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
	if err := s.Ack(ctx, id, tx); err != nil {
		t.Fatal(err)
	}
}

func TestWatcher624RejectsMalformedPersistedHash(t *testing.T) {
	for _, bad := range []string{"0x1234", "0x" + strings.Repeat("z", 64), strings.Repeat("a", 64), "0x" + strings.Repeat("a", 66)} {
		t.Run(bad[:min(len(bad), 12)], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "bad-hash")
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=? WHERE request_id=?`, bad, "bad-hash"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.ListPendingTransactions(context.Background(), 10); err == nil {
				t.Fatal("malformed hash accepted")
			}
		})
	}
}

func TestWatcher624ConfirmationRequiresMatchingSentTransaction(t *testing.T) {
	for _, action := range []string{"delete", "wrong-status", "duplicate"} {
		t.Run(action, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "p624")
			switch action {
			case "delete":
				if _, err := s.db.Exec(`DELETE FROM transactions WHERE request_id='p624'`); err != nil {
					t.Fatal(err)
				}
			case "wrong-status":
				if _, err := s.db.Exec(`UPDATE transactions SET status='failed' WHERE request_id='p624'`); err != nil {
					t.Fatal(err)
				}
			case "duplicate":
				if _, err := s.db.Exec(`INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) SELECT request_id, ?,from_address,to_address,value_wei,status,created_at,updated_at FROM transactions WHERE request_id='p624'`, common.HexToHash("0xdef456").Hex()); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.ConfirmTransaction(context.Background(), "p624", 100, 21000); err == nil {
				t.Fatal("confirmation succeeded without exactly one sent transaction")
			}
			var status string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id='p624'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != string(domain.ClaimStatusSent) {
				t.Fatalf("request status changed despite rollback: %s", status)
			}
		})
	}
}

func TestWatcher624ReversionRequiresMatchingSentTransaction(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "p624fail")
	if _, err := s.db.Exec(`DELETE FROM transactions WHERE request_id='p624fail'`); err != nil {
		t.Fatal(err)
	}
	if err := s.FailTransaction(context.Background(), "p624fail", "reverted"); err == nil {
		t.Fatal("reversion succeeded without transaction record")
	}
	var status string
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id='p624fail'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.ClaimStatusSent) {
		t.Fatalf("request status changed despite rollback: %s", status)
	}
}

func TestWatcher624RejectsMismatchedPersistedStatus(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	makeSentClaim624(t, s, "p624status")
	if _, err := s.db.Exec(`UPDATE transactions SET status='failed' WHERE request_id='p624status'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListPendingTransactions(context.Background(), 10); err == nil {
		t.Fatal("mismatched transaction status accepted")
	}
}
