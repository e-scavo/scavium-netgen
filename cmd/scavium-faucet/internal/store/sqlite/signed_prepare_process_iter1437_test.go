package sqlite

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter1437: run actual independent OS processes, not merely separate handles.
// The child uses the normal production preparation path and SQLite locking.
func TestPrepare1437ChildProcess(t *testing.T) {
	if os.Getenv("SCAVIUM_PREPARE1437_CHILD") != "1" {
		return
	}
	args := strings.Split(os.Getenv("SCAVIUM_PREPARE1437_ARGS"), "|")
	if len(args) != 5 {
		t.Fatal("invalid child arguments")
	}
	store, err := Open(args[0])
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	raw, err := hex.DecodeString(args[2])
	if err != nil {
		t.Fatal(err)
	}
	err = store.PrepareSignedTransaction(context.Background(), args[1], common.HexToHash(args[3]), raw, 7, common.HexToAddress(args[4]), 31337)
	if err != nil {
		t.Logf("rejected: %v", err)
		t.FailNow()
	}
}

func TestPrepare1437IndependentProcessesSingleCommit(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	var seq int
	var name, path string
	if err := store.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	signed := signedReconciliationTestTx(t, key)
	if signed.Nonce() != 7 {
		t.Fatalf("fixture nonce %d, expected 7", signed.Nonce())
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	claim := "claim-1437"
	if _, err := store.db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(), "SCAVIUM_PREPARE1437_CHILD=1", "SCAVIUM_PREPARE1437_ARGS="+strings.Join([]string{path, claim, hex.EncodeToString(raw), signed.Hash().Hex(), sender.Hex()}, "|"))
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(executable, "-test.run=^TestPrepare1437ChildProcess$")
			cmd.Env = env
			out, e := cmd.CombinedOutput()
			if e != nil && !strings.Contains(string(out), "rejected:") {
				results <- fmt.Errorf("child unexpected failure %v: %s", e, out)
				return
			}
			if e == nil {
				results <- nil
			} else {
				results <- e
			}
		}()
	}
	wg.Wait()
	close(results)
	successes := 0
	for e := range results {
		if e == nil {
			successes++
		} else if _, ok := e.(*exec.ExitError); !ok {
			t.Fatal(e)
		}
	}
	if successes != 1 {
		t.Fatalf("expected one successful process, got %d", successes)
	}
	var count int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&count); err != nil || count != 1 {
		t.Fatalf("durable journal count=%d err=%v", count, err)
	}
}

// Iter1438: a separate process must honor a historical transfer even when
// the signed journal has been lost. No replacement signature may be committed.
func TestPrepare1438IndependentProcessHistoricalBarrier(t *testing.T) {
	store := openTempStore(t)
	defer store.Close()
	var seq int
	var name, path string
	if err := store.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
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
	claim := "claim-1438"
	if _, err := store.db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?, '1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(`INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?, '0x1111111111111111111111111111111111111111111111111111111111111111',?,?,'1','failed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex(), sender.Hex()); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(executable, "-test.run=^TestPrepare1437ChildProcess$")
	cmd.Env = append(os.Environ(), "SCAVIUM_PREPARE1437_CHILD=1", "SCAVIUM_PREPARE1437_ARGS="+strings.Join([]string{path, claim, hex.EncodeToString(raw), signed.Hash().Hex(), sender.Hex()}, "|"))
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "historical payout transfer") {
		t.Fatalf("child did not reject historical transfer: err=%v output=%s", err, out)
	}
	var count int
	if err := store.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claim).Scan(&count); err != nil || count != 0 {
		t.Fatalf("journal count=%d err=%v", count, err)
	}
}
