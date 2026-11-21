package sqlite

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter1441: crash the *production* preparation method while another process
// holds SQLite's writer lock. Unlike the synthetic INSERT test in iter1439,
// this invokes all production validation and its transaction acquisition.
func TestPrepare1441ProductionCrashChild(t *testing.T) {
	if os.Getenv("SCAVIUM_PREPARE1441_CHILD") != "1" {
		return
	}
	args := strings.Split(os.Getenv("SCAVIUM_PREPARE1441_ARGS"), "|")
	if len(args) != 5 {
		t.Fatal("invalid child args")
	}
	s, err := Open(args[0])
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	raw, err := hex.DecodeString(args[2])
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("PREPARE1441_READY")
	_ = os.Stdout.Sync()
	err = s.PrepareSignedTransaction(context.Background(), args[1], common.HexToHash(args[3]), raw, 7, common.HexToAddress(args[4]), 31337)
	if err != nil {
		t.Fatalf("production preparation: %v", err)
	}
	fmt.Println("PREPARE1441_COMMITTED")
	_ = os.Stdout.Sync()
}

func TestPrepare1441KillBlockedProductionPreparation(t *testing.T) {
	if os.Getenv("SCAVIUM_PREPARE1441_CHILD") != "" {
		return
	}
	s := openTempStore(t)
	defer s.Close()
	var seq int
	var name, path string
	if err := s.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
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
	claim := "claim-1441"
	if _, err = s.db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	// Acquire a real write lock before allowing the production child to proceed.
	lock, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Rollback()
	if _, err = lock.Exec(`UPDATE requests SET updated_at=updated_at WHERE id=?`, claim); err != nil {
		t.Fatal(err)
	}
	out, err := os.CreateTemp(t.TempDir(), "production-crash-*")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestPrepare1441ProductionCrashChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_PREPARE1441_CHILD=1", "SCAVIUM_PREPARE1441_ARGS="+strings.Join([]string{path, claim, hex.EncodeToString(raw), signed.Hash().Hex(), sender.Hex()}, "|"))
	cmd.Stdout = out
	cmd.Stderr = out
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := false
	for i := 0; i < 200; i++ {
		b, _ := os.ReadFile(out.Name())
		if strings.Contains(string(b), "PREPARE1441_READY") {
			ready = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		b, _ := os.ReadFile(out.Name())
		t.Fatalf("child did not reach production entry: %s", b)
	}
	time.Sleep(50 * time.Millisecond)
	if err = cmd.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	if err = lock.Commit(); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&count); err != nil || count != 0 {
		t.Fatalf("killed production call left journal count=%d: %v", count, err)
	}
	if err = s.PrepareSignedTransaction(context.Background(), claim, signed.Hash(), raw, signed.Nonce(), sender, 31337); err != nil {
		t.Fatalf("retry after crash: %v", err)
	}
	if err = s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&count); err != nil || count != 1 {
		t.Fatalf("retry journal count=%d: %v", count, err)
	}
}

// Iter1442: a child that has returned from the real production COMMIT is
// killed before orderly shutdown. A new process must see its journal and
// refuse replay; no synthetic journal INSERT is used.
func TestPrepare1442ProductionCommitChild(t *testing.T) {
	if os.Getenv("SCAVIUM_PREPARE1442_CHILD") != "1" {
		return
	}
	args := strings.Split(os.Getenv("SCAVIUM_PREPARE1442_ARGS"), "|")
	if len(args) != 5 {
		t.Fatal("invalid child args")
	}
	s, err := Open(args[0])
	if err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(args[2])
	if err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(context.Background(), args[1], common.HexToHash(args[3]), raw, 7, common.HexToAddress(args[4]), 31337); err != nil {
		t.Fatal(err)
	}
	fmt.Println("PREPARE1442_COMMITTED")
	_ = os.Stdout.Sync()
	for {
		time.Sleep(time.Hour)
	}
}
func TestPrepare1442KillAfterProductionCommit(t *testing.T) {
	if os.Getenv("SCAVIUM_PREPARE1442_CHILD") != "" {
		return
	}
	s := openTempStore(t)
	var seq int
	var name, path string
	if err := s.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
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
	claim := "claim-1442"
	if _, err = s.db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := os.CreateTemp(t.TempDir(), "production-commit-*")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestPrepare1442ProductionCommitChild$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_PREPARE1442_CHILD=1", "SCAVIUM_PREPARE1442_ARGS="+strings.Join([]string{path, claim, hex.EncodeToString(raw), signed.Hash().Hex(), sender.Hex()}, "|"))
	cmd.Stdout = out
	cmd.Stderr = out
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	ready := false
	for i := 0; i < 200; i++ {
		b, _ := os.ReadFile(out.Name())
		if strings.Contains(string(b), "PREPARE1442_COMMITTED") {
			ready = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ready {
		b, _ := os.ReadFile(out.Name())
		t.Fatalf("production commit checkpoint missing: %s", b)
	}
	if err = cmd.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var count int
	if err = reopened.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&count); err != nil || count != 1 {
		t.Fatalf("committed journal missing count=%d: %v", count, err)
	}
	if err = reopened.PrepareSignedTransaction(context.Background(), claim, signed.Hash(), raw, signed.Nonce(), sender, 31337); err == nil {
		t.Fatal("replay accepted after production COMMIT and SIGKILL")
	}
	if err = reopened.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&count); err != nil || count != 1 {
		t.Fatalf("replay mutated journal count=%d: %v", count, err)
	}
}
