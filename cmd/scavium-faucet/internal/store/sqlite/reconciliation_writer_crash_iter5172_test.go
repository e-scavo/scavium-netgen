package sqlite

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter5172: emulate a killed process while SQLite has an uncommitted write
// transaction. SQLite must discard that transaction, release its writer lock,
// and allow a fresh operator to reconcile the original signed journal once.
func TestRecovery5172KilledSQLiteWriterChild(t *testing.T) {
	if os.Getenv("SCAVIUM_5172_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_5172_DB"))
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`UPDATE requests SET status='failed' WHERE id=?`, os.Getenv("SCAVIUM_5172_CLAIM")); err != nil {
		t.Fatal(err)
	}
	// Verify that the write was actually made inside the uncommitted transaction.
	var status string
	if err := tx.QueryRow(`SELECT status FROM requests WHERE id=?`, os.Getenv("SCAVIUM_5172_CLAIM")).Scan(&status); err != nil || status != "failed" {
		t.Fatalf("uncommitted write: status=%q err=%v", status, err)
	}
	if err := os.WriteFile(os.Getenv("SCAVIUM_5172_READY"), []byte("writer-open"), 0600); err != nil {
		t.Fatal(err)
	}
	// Exit without committing, rolling back, closing the DB or running defers.
	os.Exit(0)
}

func TestRecovery5173WriterCrashRollbackThenDurableResolution(t *testing.T) {
	s, id := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	ready := t.TempDir() + "/ready"
	child := exec.Command(os.Args[0], "-test.run=^TestRecovery5172KilledSQLiteWriterChild$")
	child.Env = append(os.Environ(), "SCAVIUM_5172_CHILD=1", "SCAVIUM_5172_DB="+path, "SCAVIUM_5172_CLAIM="+id, "SCAVIUM_5172_READY="+ready)
	if out, err := child.CombinedOutput(); err != nil {
		t.Fatalf("writer crash child: %v: %s", err, out)
	}
	if _, err := os.Stat(ready); err != nil {
		t.Fatalf("writer did not reach uncommitted state: %v", err)
	}
	recovered, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer recovered.Close()
	var status, hash string
	if err := recovered.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status == "failed" {
		t.Fatal("killed writer's uncommitted request status leaked into durable state")
	}
	if err := recovered.db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102, header: header, receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockHash: header.Hash(), BlockNumber: big.NewInt(100), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	summary, err := recovered.ReconcileConfirmedSignedTransactionsOnce345(ctx, rpc, 3, "writer-crash-5173", 5*time.Second, 1)
	if err != nil {
		t.Fatalf("reconcile after killed writer: %v", err)
	}
	if summary.Resolved != 1 || rpc.sends != 0 {
		t.Fatalf("unexpected result %+v sends=%d", summary, rpc.sends)
	}
	if err := recovered.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" {
		t.Fatalf("request status after recovery: %s", status)
	}
	var observations, pending int
	if err := recovered.db.QueryRow(`SELECT COUNT(*) FROM reconciliation_observations WHERE claim_id=?`, id).Scan(&observations); err != nil {
		t.Fatal(err)
	}
	if err := recovered.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil {
		t.Fatal(err)
	}
	if observations != 1 || pending != 0 {
		t.Fatal(fmt.Sprintf("incomplete durable resolution: observations=%d pending=%d", observations, pending))
	}
}
