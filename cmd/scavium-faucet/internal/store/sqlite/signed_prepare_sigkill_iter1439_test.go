package sqlite

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/crypto"
)

// Iter1439-1440: independently crash a SQLite writer at both sides of a
// signed-journal COMMIT. The child never executes transaction cleanup; the
// parent reopens the file to check durable evidence and retry eligibility.
func TestPrepare1439CrashChild(t *testing.T) {
	mode := os.Getenv("SCAVIUM_PREPARE1439_MODE")
	if mode == "" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_PREPARE1439_DB"))
	if err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = tx.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES ('crash1439','0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',X'01',7,'0x0000000000000000000000000000000000000001',31337,'2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	if mode == "after" {
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	fmt.Println("PREPARE1439_CHECKPOINT")
	_ = os.Stdout.Sync()
	for {
		time.Sleep(time.Hour)
	}
}

func TestPrepare1439SIGKILLBeforeCommitRollback(t *testing.T) { checkPrepareCrash1439(t, "before") }
func TestPrepare1440SIGKILLAfterCommitPersists(t *testing.T)  { checkPrepareCrash1439(t, "after") }
func checkPrepareCrash1439(t *testing.T, mode string) {
	s := openTempStore(t)
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('crash1439',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := os.CreateTemp(t.TempDir(), "prepare-crash-*")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestPrepare1439CrashChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_PREPARE1439_MODE="+mode, "SCAVIUM_PREPARE1439_DB="+path)
	cmd.Stdout = out
	cmd.Stderr = out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := false
	for i := 0; i < 200; i++ {
		b, _ := os.ReadFile(out.Name())
		if strings.Contains(string(b), "PREPARE1439_CHECKPOINT") {
			ready = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		b, _ := os.ReadFile(out.Name())
		t.Fatalf("child checkpoint missing: %s", b)
	}
	if err := cmd.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var count int
	if err := reopened.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='crash1439'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	expected := 0
	if mode == "after" {
		expected = 1
	}
	if count != expected {
		t.Fatalf("%s: durable count %d expected %d", mode, count, expected)
	}
	err = reopened.PrepareSignedTransaction(context.Background(), "crash1439", signed.Hash(), raw, signed.Nonce(), sender, 31337)
	if mode == "before" && err != nil {
		t.Fatalf("rollback prevented valid retry: %v", err)
	}
	if mode == "after" && err == nil {
		t.Fatal("committed evidence allowed duplicate signature")
	}
	if err := reopened.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='crash1439'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("final journal count %d: %v", count, err)
	}
}
