package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2458: terminate a real OS process after the durable signed journal has
// been written but while the RPC broadcast is in progress. The fake RPC never
// reaches a live network; its entry is a deterministic crash checkpoint.
type killBroadcastRPC2458 struct {
	*sqliteCrashRPC944
	ready string
}

func (r *killBroadcastRPC2458) SendTransaction(_ context.Context, tx *types.Transaction) error {
	if err := os.WriteFile(r.ready, []byte(tx.Hash().Hex()), 0600); err != nil {
		return err
	}
	select {} // parent kills this process at the broadcast boundary
}
func TestSender2458BroadcastCrashChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2458_CHILD") != "1" {
		return
	}
	path := os.Getenv("SCAVIUM_2458_DB")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	claim := "sender-2458"
	signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatal(err)
	}
	rpc := &killBroadcastRPC2458{sqliteCrashRPC944: &sqliteCrashRPC944{store: s, claim: claim}, ready: os.Getenv("SCAVIUM_2458_READY")}
	sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	c := testClaim(claim)
	c.TokenType = domain.TokenTypeNative
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	_, err = sender.Send(context.Background(), c)
	t.Fatalf("unexpected return from crash checkpoint: %v", err)
}
func TestSender2458SIGKILLDuringBroadcastRecovery(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("SIGKILL process boundary requires Linux")
	}
	path := filepath.Join(t.TempDir(), "broadcast.db")
	ready := filepath.Join(t.TempDir(), "broadcast.ready")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	claim := "sender-2458"
	c := testClaim(claim)
	c.TokenType = domain.TokenTypeNative
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err = s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestSender2458BroadcastCrashChild$")
	cmd.Env = append(os.Environ(), "SCAVIUM_2458_CHILD=1", "SCAVIUM_2458_DB="+path, "SCAVIUM_2458_READY="+ready)
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	var hash string
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		raw, e := os.ReadFile(ready)
		if e == nil {
			hash = string(raw)
			break
		}
		if cmd.ProcessState != nil {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if hash == "" {
		t.Fatal("broadcast checkpoint not reached")
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	// Iter2459: independent successor processes must honor the signed journal
	// even when the original broadcaster was forcibly killed.
	const successors = 8
	var wg sync.WaitGroup
	failures := make(chan error, successors)
	for i := 0; i < successors; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			child := exec.Command(os.Args[0], "-test.run=^TestSender2456IndependentRestartChild$")
			child.Env = append(os.Environ(), "SCAVIUM_2456_CHILD=1", "SCAVIUM_2456_DB="+path, "SCAVIUM_2456_CLAIM="+claim)
			if output, e := child.CombinedOutput(); e != nil {
				failures <- fmt.Errorf("successor %d: %w: %s", index, e, output)
			}
		}(i)
	}
	wg.Wait()
	close(failures)
	for e := range failures {
		t.Error(e)
	}
	if t.Failed() {
		return
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var persisted string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&persisted); err != nil {
		t.Fatal(err)
	}
	if persisted != hash {
		t.Fatalf("durable signed hash %q differs from broadcast %q", persisted, hash)
	}
	// Independently restarted sender must not rebroadcast an unresolved signed tx.
	signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatal(err)
	}
	rpc := &ambiguousSQLiteRPC2454{sqliteCrashRPC944: &sqliteCrashRPC944{store: s, claim: claim}}
	sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err = sender.Send(ctx, c); err == nil || rpc.calls != 0 {
		t.Fatalf("restarted broadcast: err=%v calls=%d", err, rpc.calls)
	}
	unavailable := recovery913Canonical(hash)
	unavailable.receipt = nil
	unavailable.receiptErr = errors.New("provider unavailable")
	if err = recovery914RunWithStableLease(s, unavailable, "kill2458-unavailable"); err == nil {
		t.Fatal("unavailable provider confirmed")
	}
	recovery913Counts(t, s, claim, 0, 1)
	// A SIGKILL releases the OS flock but not the durable broadcast marker.
	// Verify canonical receipt, block identity and depth before reconciliation.
	header := &types.Header{Number: big.NewInt(10)}
	reader := chainReader2703{receipt: &types.Receipt{TxHash: common.HexToHash(hash), BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}, header: header, head: 12}
	if err = s.ReleaseVerifiedBroadcastBarrier2705(ctx, reader, 3); err != nil {
		t.Fatalf("canonical RPC barrier release: %v", err)
	}
	canonical := recovery913Canonical(hash)
	if err = recovery914RunWithStableLease(s, canonical, "kill2458-canonical"); err != nil {
		t.Fatal(fmt.Errorf("canonical recovery: %w", err))
	}
	recovery913Counts(t, s, claim, 1, 0)
	if canonical.sends != 0 {
		t.Fatal("recovery rebroadcasted")
	}
}
