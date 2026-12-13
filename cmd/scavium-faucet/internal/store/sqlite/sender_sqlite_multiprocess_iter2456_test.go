package sqlite

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2456: a separate OS process, not just a reopened connection in the
// original process, must honor a signed attempt prepared before an ambiguous
// RPC response. No live RPC is contacted by this test.
func TestSender2456IndependentRestartChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2456_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2456_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	claim := os.Getenv("SCAVIUM_2456_CLAIM")
	signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatal(err)
	}
	rpc := &ambiguousSQLiteRPC2454{sqliteCrashRPC944: &sqliteCrashRPC944{store: s, claim: claim}}
	sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	c := testClaim(claim)
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	_, err = sender.Send(context.Background(), c)
	if err == nil || rpc.calls != 0 {
		t.Fatalf("independent process replay: err=%v broadcast=%d", err, rpc.calls)
	}
	var count int
	if err = s.db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&count); err != nil || count != 1 {
		t.Fatalf("journal changed: count=%d err=%v", count, err)
	}
}

func TestSender2456IndependentProcessCannotRebroadcast(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("process isolation exercised on Linux")
	}
	path := filepath.Join(t.TempDir(), "sender2456.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	claim := "sender-2456"
	c := testClaim(claim)
	c.TokenType = domain.TokenTypeNative
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err = s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim); err != nil {
		t.Fatal(err)
	}
	signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatal(err)
	}
	rpc := &ambiguousSQLiteRPC2454{sqliteCrashRPC944: &sqliteCrashRPC944{store: s, claim: claim}}
	sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
	sender.SetJournal(s)
	sender.RequireDurableLiveSafety()
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err = sender.Send(ctx, c); !chain.IsBroadcastUncertain(err) || rpc.calls != 1 {
		t.Fatalf("ambiguous setup: %v calls=%d", err, rpc.calls)
	}
	hash := rpc.accepted.Hex()
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	// Iter2457: concurrently restarting processes must all observe the same
	// durable unresolved attempt and must not independently rebroadcast.
	const successors = 8
	var wg sync.WaitGroup
	failures := make(chan error, successors)
	for i := 0; i < successors; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run=^TestSender2456IndependentRestartChild$")
			cmd.Env = append(os.Environ(), "SCAVIUM_2456_CHILD=1", "SCAVIUM_2456_DB="+path, "SCAVIUM_2456_CLAIM="+claim)
			if out, e := cmd.CombinedOutput(); e != nil {
				failures <- fmt.Errorf("restart %d: %w: %s", index, e, out)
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
	var stored string
	if err = s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&stored); err != nil || stored != hash {
		t.Fatalf("signed hash changed: %q want %q err=%v", stored, hash, err)
	}
	unavailable := recovery913Canonical(hash)
	unavailable.receipt = nil
	unavailable.receiptErr = errors.New("RPC unavailable")
	if err = recovery914RunWithStableLease(s, unavailable, "sender2456-unavailable"); err == nil {
		t.Fatal("unavailable RPC confirmed payment")
	}
	recovery913Counts(t, s, claim, 0, 1)
	canonical := recovery913Canonical(hash)
	if err = recovery914RunWithStableLease(s, canonical, "sender2456-recovered"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, s, claim, 1, 0)
	if unavailable.sends != 0 || canonical.sends != 0 {
		t.Fatal("recovery broadcasted again")
	}
}
