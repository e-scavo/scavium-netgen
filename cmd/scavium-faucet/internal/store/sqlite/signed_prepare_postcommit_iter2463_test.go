package sqlite

import (
	"bytes"
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

// Iter2463: kill a real writer AFTER SQLite Commit returned, but BEFORE
// PrepareSignedTransaction returned. This is a distinct failure boundary
// from the uncommitted INSERT crash covered by iter2462.
func TestSignedPrepare2463SIGKILLAfterCommit(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux process SIGKILL required")
	}
	path := filepath.Join(t.TempDir(), "postcommit.db")
	ready := filepath.Join(t.TempDir(), "postcommit.ready")
	seed, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = seed.db.ExecContext(context.Background(), `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1', 'sending', '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "prepare-2462", common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err = seed.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestSignedPrepare2462Child$")
	cmd.Env = append(os.Environ(), "SCAVIUM_2462_CHILD=1", "SCAVIUM_2462_DB="+path, "SCAVIUM_2462_READY="+ready, "SCAVIUM_2462_STAGE=postcommit")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err = os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("postcommit checkpoint not reached: %s", stderr.String())
		}
		time.Sleep(15 * time.Millisecond)
	}
	// Independent reader must already observe durable signed journal.
	reader, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	count, err := reader.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("postcommit journal not visible: count=%d err=%v", count, err)
	}
	storedHash, storedRaw, err := reader.SignedTransactionAttempt(ctx, "prepare-2462")
	var signedTx types.Transaction
	if err == nil {
		err = signedTx.UnmarshalBinary(storedRaw)
	}
	if err != nil || storedHash != signedTx.Hash() {
		t.Fatalf("signed identity changed: hash=%s err=%v", storedHash, err)
	}
	if err = reader.Close(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	successor, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer successor.Close()
	count, err = successor.UnresolvedSignedTransactionCount(ctx)
	if err != nil || count != 1 {
		t.Fatalf("durable journal lost after kill: count=%d err=%v", count, err)
	}
	successorHash, successorRaw, err := successor.SignedTransactionAttempt(ctx, "prepare-2462")
	if err != nil || successorHash != storedHash || !bytes.Equal(successorRaw, storedRaw) {
		t.Fatalf("signed identity changed across restart: %v", err)
	}
	_, _, sender := signedFixture93(t, 7)
	if err = successor.PrepareSignedTransaction(ctx, "prepare-2462", storedHash, storedRaw, 7, sender, 31337); err == nil {
		t.Fatal("duplicate signed preparation after durable commit")
	}
	// Iter2464: independent successor connections contend against the durable
	// journal. Every attempt must fail closed; none may replace the identity.
	var wg sync.WaitGroup
	errorsSeen := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			other, openErr := Open(path)
			if openErr != nil {
				errorsSeen <- openErr
				return
			}
			defer other.Close()
			if prepErr := other.PrepareSignedTransaction(ctx, "prepare-2462", storedHash, storedRaw, 7, sender, 31337); prepErr == nil {
				errorsSeen <- fmt.Errorf("concurrent successor accepted duplicate signed attempt")
			}
		}()
	}
	wg.Wait()
	close(errorsSeen)
	for concurrentErr := range errorsSeen {
		t.Fatal(concurrentErr)
	}
	// Iter2465: the durable post-commit journal is also an active recovery
	// fence. A provider outage must leave it unresolved, and a canonical
	// receipt must resolve it without creating a second signed attempt.
	unavailable := recovery913Canonical(storedHash.Hex())
	unavailable.receipt = nil
	unavailable.receiptErr = fmt.Errorf("provider unavailable during recovery")
	if err := recovery914RunWithStableLease(successor, unavailable, "prepare-2465-offline"); err == nil {
		t.Fatal("provider outage incorrectly resolved signed journal")
	}
	if count, err := successor.UnresolvedSignedTransactionCount(ctx); err != nil || count != 1 {
		t.Fatalf("unresolved signed journal lost during outage: count=%d err=%v", count, err)
	}
	finalHash, finalRaw, finalErr := successor.SignedTransactionAttempt(ctx, "prepare-2462")
	if finalErr != nil || finalHash != storedHash || !bytes.Equal(finalRaw, storedRaw) {
		t.Fatalf("concurrent successor mutated durable signed identity: %v", finalErr)
	}
	// Iter2466: a canonical observation may complete the same durable
	// journal after a prior provider outage; it must not rebroadcast.
	canonical := recovery913Canonical(storedHash.Hex())
	if err := recovery914RunWithStableLease(successor, canonical, "prepare-2466-canonical"); err != nil {
		t.Fatalf("canonical recovery after postcommit SIGKILL: %v", err)
	}
	if unavailable.sends != 0 || canonical.sends != 0 {
		t.Fatal("recovery attempted a second broadcast")
	}
	// Iter2467: repeated canonical reconciliation is idempotent even after
	// the journal was durably resolved by the first successor.
	if err := recovery914RunWithStableLease(successor, canonical, "prepare-2467-repeat"); err != nil {
		t.Fatalf("repeat canonical recovery: %v", err)
	}
	if count, err := successor.UnresolvedSignedTransactionCount(ctx); err != nil || count != 0 {
		t.Fatalf("canonical recovery did not resolve journal: count=%d err=%v", count, err)
	}
}
