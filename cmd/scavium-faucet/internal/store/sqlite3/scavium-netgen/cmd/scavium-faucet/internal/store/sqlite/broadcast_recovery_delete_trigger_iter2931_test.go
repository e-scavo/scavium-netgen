package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// A DELETE trigger may recreate the marker after the recovery preflight.
// Recovery must roll back rather than report that the sender is no longer fenced.
func TestBroadcast2931RecoveryRejectsRecreatedMarker(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("SIGKILL requires Linux")
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "recover-trigger.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ready := filepath.Join(t.TempDir(), "ready")
	child := exec.Command(os.Args[0], "-test.run=^TestBroadcast2915SIGKILLChild$")
	child.Env = append(os.Environ(), "SCAVIUM_2915_CHILD=yes", "SCAVIUM_2915_DB="+path, "SCAVIUM_2915_READY="+ready)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, e := os.Stat(ready); e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("sender timeout")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err == nil {
		t.Fatal("sender not killed")
	}
	id := "signed-rpc-killed-2915"
	var stored string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	hash := common.HexToHash(stored)
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	reader := chainReader2703{receipt: receipt, header: header, head: 12}
	_, err = s.db.ExecContext(ctx, `CREATE TRIGGER resurrect2931 AFTER DELETE ON broadcast_inflight BEGIN INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(OLD.id,OLD.claim_id,OLD.tx_hash); END`)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err == nil {
		t.Fatal("recreated barrier accepted")
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=? AND tx_hash=?`, id, hash.Hex()).Scan(&n); err != nil || n != 1 {
		t.Fatalf("marker lost: %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER resurrect2931`); err != nil {
		t.Fatal(err)
	}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("marker retained: %d %v", n, err)
	}
}
