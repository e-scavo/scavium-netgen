package sqlite

import (
	"bytes"
	"context"
	"fmt"
	"github.com/ethereum/go-ethereum/core/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

// Iter2596: reuse the same signed bytes in parent and child, so a process
// crash cannot be mistaken for a different payout identity.
func TestVersionedPrepare2596Child(t *testing.T) {
	if os.Getenv("SCAVIUM_2596_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2596_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	raw, err := os.ReadFile(os.Getenv("SCAVIUM_2596_PAYLOAD"))
	if err != nil {
		t.Fatal(err)
	}
	var signed types.Transaction
	if err = signed.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	signer := types.LatestSignerForChainID(signed.ChainId())
	sender, err := types.Sender(signer, &signed)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(context.Background(), signedPrepareCheckpointKey2460{}, func(stage string) {
		if stage != os.Getenv("SCAVIUM_2596_STAGE") {
			return
		}
		if err := os.WriteFile(os.Getenv("SCAVIUM_2596_READY"), []byte(stage), 0600); err != nil {
			t.Fatal(err)
		}
		select {}
	})
	t.Fatalf("unexpected prepare completion: %v", s.PrepareSignedTransaction(ctx, "versioned-2596", signed.Hash(), raw, 7, sender, 31337))
}

// Iter2596-2597: kill a real process on both sides of SQLite Commit for a
// version-1 reservation, then prove a separate process/connection observes
// exactly the authorized journal and never admits a duplicate payout.
func TestVersionedPrepare2596And2597CrashBoundary(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires Linux SIGKILL")
	}
	for _, stage := range []string{"precommit", "postcommit"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()
			dir := t.TempDir()
			dbPath := filepath.Join(dir, "faucet.db")
			payloadPath := filepath.Join(dir, "signed.bin")
			ready := filepath.Join(dir, "ready")
			s, err := Open(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			hash, raw, sender := signedFixture93(t, 7)
			var signed types.Transaction
			if err = signed.UnmarshalBinary(raw); err != nil {
				t.Fatal(err)
			}
			recipient := signed.To()
			if recipient == nil {
				t.Fatal("fixture must be transfer")
			}
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, "versioned-2596", recipient.Hex())
			if err != nil {
				t.Fatal(err)
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(payloadPath, raw, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestVersionedPrepare2596Child$")
			cmd.Env = append(os.Environ(), "SCAVIUM_2596_CHILD=1", "SCAVIUM_2596_DB="+dbPath, "SCAVIUM_2596_PAYLOAD="+payloadPath, "SCAVIUM_2596_READY="+ready, "SCAVIUM_2596_STAGE="+stage)
			var output bytes.Buffer
			cmd.Stderr = &output
			if err = cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			deadline := time.Now().Add(12 * time.Second)
			for {
				if _, e := os.Stat(ready); e == nil {
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("checkpoint not reached: %s", output.String())
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err = cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = cmd.Wait()
			successor, err := Open(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			defer successor.Close()
			count, err := successor.UnresolvedSignedTransactionCount(ctx)
			if err != nil {
				t.Fatal(err)
			}
			expected := 0
			if stage == "postcommit" {
				expected = 1
			}
			if count != expected {
				t.Fatalf("%s: journal count=%d want=%d", stage, count, expected)
			}
			if stage == "precommit" {
				// Iter2598: independent successor connections contend after
				// the previous process died with an uncommitted journal.
				const contenders = 6
				var wg sync.WaitGroup
				successes := make(chan bool, contenders)
				for i := 0; i < contenders; i++ {
					wg.Add(1)
					go func() {
						defer wg.Done()
						other, e := Open(dbPath)
						if e != nil {
							successes <- false
							return
						}
						defer other.Close()
						successes <- other.PrepareSignedTransaction(ctx, "versioned-2596", hash, raw, 7, sender, 31337) == nil
					}()
				}
				wg.Wait()
				close(successes)
				n := 0
				for success := range successes {
					if success {
						n++
					}
				}
				if n != 1 {
					t.Fatalf("concurrent successors committed %d journals, want one", n)
				}
			} else {
				storedHash, storedRaw, e := successor.SignedTransactionAttempt(ctx, "versioned-2596")
				if e != nil || storedHash != hash || !bytes.Equal(storedRaw, raw) {
					t.Fatalf("durable identity: %v", e)
				}
			}
			if err = successor.PrepareSignedTransaction(ctx, "versioned-2596", hash, raw, 7, sender, 31337); err == nil {
				t.Fatal("duplicate preparation after commit")
			}
			count, err = successor.UnresolvedSignedTransactionCount(ctx)
			if err != nil || count != 1 {
				t.Fatal(fmt.Errorf("unexpected final journal count %d: %w", count, err))
			}
		})
	}
}
