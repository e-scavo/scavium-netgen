package app

import (
	"context"
	"database/sql"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	store "scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	_ "modernc.org/sqlite"
)

// This subprocess holds the real kernel broadcast lock until SIGKILL. The
// parent cannot manufacture the post-crash lock state by closing a Store.
func TestWorker2790CrashChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2790_CHILD") != "1" {
		return
	}
	ctx := context.Background()
	s, err := store.Open(os.Getenv("SCAVIUM_2790_DB"))
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 79, GasPrice: big.NewInt(1), Gas: 21000, To: &addr, Value: big.NewInt(1)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", os.Getenv("SCAVIUM_2790_DB"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, "crash-2790", addr.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "crash-2790", signed.Hash(), raw, 79, addr, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, "crash-2790", signed.Hash()); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(os.Getenv("SCAVIUM_2790_READY"), []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	for {
		time.Sleep(time.Hour)
	}
}

// Iter2793: the recovery subprocess deliberately dies after the durable
// reconciler returns, but before its caller receives an acknowledgement.
// The parent must treat the subsequent restart as an observation, not a new
// authorization to broadcast or to create a second confirmation.
func TestWorker2793RecoveryAckLostChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2793_ACK_CHILD") != "1" {
		return
	}
	path := os.Getenv("SCAVIUM_2793_DB")
	s, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var hashText string
	if err := db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id='crash-2790'`).Scan(&hashText); err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC2790{hash: common.HexToHash(hashText), header: &types.Header{Number: big.NewInt(10)}}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	callback, err := liveRecoveryCallback472(cfg, s, rpc)
	if err != nil {
		t.Fatal(err)
	}
	if err := liveWorkerRecoveryPreflight2782(cfg, s, rpc, callback)(context.Background()); err != nil {
		t.Fatal(err)
	}
	if rpc.sends != 0 {
		t.Fatal("recovery retransmitted payout")
	}
	if err := os.WriteFile(os.Getenv("SCAVIUM_2793_COMMITTED"), []byte("committed"), 0600); err != nil {
		t.Fatal(err)
	}
	os.Exit(75)
}

type recoveryRPC2790 struct {
	chain.ChainClient
	hash    common.Hash
	header  *types.Header
	sends   int
	chainID int64
	head    uint64
	missing bool
}

func (r *recoveryRPC2790) ChainID(context.Context) (*big.Int, error) {
	if r.chainID != 0 {
		return big.NewInt(r.chainID), nil
	}
	return big.NewInt(31337), nil
}
func (r *recoveryRPC2790) TransactionReceipt(_ context.Context, h common.Hash) (*types.Receipt, error) {
	if h != r.hash || r.missing {
		return nil, context.Canceled
	}
	return &types.Receipt{TxHash: r.hash, BlockNumber: big.NewInt(10), BlockHash: r.header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}, nil
}
func (r *recoveryRPC2790) HeaderByNumber(_ context.Context, n *big.Int) (header6565 *types.Header, err6565 error) {
	defer rememberCanonicalFixture6565(r, &header6565, &err6565)
	return r.header, nil
}
func (r *recoveryRPC2790) BlockNumber(context.Context) (uint64, error) {
	if r.head != 0 {
		return r.head, nil
	}
	return 12, nil
}
func (r *recoveryRPC2790) SendTransaction(context.Context, *types.Transaction) error {
	r.sends++
	return nil
}

func TestWorker2790SIGKILLStrictRecoveryAndNextCycle(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires SIGKILL and flock")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "worker.db")
	ready := filepath.Join(dir, "ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestWorker2790CrashChild$")
	// The child may be running 100+ schema upgrades under concurrent test load.
	// Capture any startup failure rather than reporting only a missing marker.
	startupLog, logErr := os.CreateTemp(t.TempDir(), "subprocess-*.log")
	if logErr != nil {
		t.Fatal(logErr)
	}
	defer startupLog.Close()
	cmd.Stdout, cmd.Stderr = startupLog, startupLog
	cmd.Env = append(os.Environ(), "SCAVIUM_2790_CHILD=1", "SCAVIUM_2790_DB="+path, "SCAVIUM_2790_READY="+ready)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(45 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			break
		}
		if time.Now().After(deadline) {
			output, _ := os.ReadFile(startupLog.Name())
			t.Fatalf("child never entered broadcast window: child output: %s", output)
		}
		time.Sleep(20 * time.Millisecond)
	}
	s, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var hashText string
	if err := db.QueryRow(`SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id='crash-2790'`).Scan(&hashText); err != nil {
		t.Fatal(err)
	}
	rpc := &recoveryRPC2790{hash: common.HexToHash(hashText), header: &types.Header{Number: big.NewInt(10)}}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	callback, err := liveRecoveryCallback472(cfg, s, rpc)
	if err != nil {
		t.Fatal(err)
	}
	gate := liveWorkerRecoveryPreflight2782(cfg, s, rpc, callback)
	if err := gate(context.Background()); err == nil {
		t.Fatal("live broadcast lock was recovered while child still running")
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("SIGKILL not observed")
	}
	// Iter2791: a dead sender does not authorize recovery without canonical
	// evidence. Wrong chain, missing receipt and insufficient finality must
	// leave both journal and RPC marker durable, without rebroadcast.
	for _, tc := range []struct {
		name    string
		chainID int64
		missing bool
		head    uint64
	}{
		{name: "wrong-chain", chainID: 1},
		{name: "missing-receipt", missing: true},
		{name: "insufficient-finality", head: 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rpc.chainID = tc.chainID
			rpc.missing = tc.missing
			rpc.head = tc.head
			if err := gate(context.Background()); err == nil {
				t.Fatal("recovery accepted invalid canonical evidence")
			}
			var markers, pending int
			if err := db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow(`SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='crash-2790' AND resolved_at IS NULL`).Scan(&pending); err != nil {
				t.Fatal(err)
			}
			if markers != 1 || pending != 1 || rpc.sends != 0 {
				t.Fatalf("invalid evidence mutated durable state: markers=%d pending=%d sends=%d", markers, pending, rpc.sends)
			}
		})
	}
	rpc.chainID = 0
	rpc.missing = false
	rpc.head = 0
	// Iter2793: recover in a distinct process and lose the external ACK
	// after the SQLite commit. This is stronger than retrying on the same
	// Store handle: it exercises the post-crash durable state from disk.
	committed := filepath.Join(dir, "committed")
	ackChild := exec.Command(os.Args[0], "-test.run=^TestWorker2793RecoveryAckLostChild$")
	ackChild.Env = append(os.Environ(), "SCAVIUM_2793_ACK_CHILD=1", "SCAVIUM_2793_DB="+path, "SCAVIUM_2793_COMMITTED="+committed)
	ackOutput, ackErr := ackChild.CombinedOutput()
	if ackErr == nil {
		t.Fatalf("recovery child unexpectedly acknowledged: %s", ackOutput)
	}
	if _, err := os.Stat(committed); err != nil {
		t.Fatalf("recovery did not commit before lost ACK: %v; child=%s", err, ackOutput)
	}
	if err := gate(context.Background()); err != nil {
		t.Fatalf("retry after lost recovery ACK: %v", err)
	}
	if err := gate(context.Background()); err != nil {
		t.Fatalf("next worker cycle: %v", err)
	}
	// Iter2794: two independently opened worker instances may concurrently
	// observe a previously committed reconciliation. Neither is authorized to
	// recreate a proof or to send the signed transaction again.
	var wg sync.WaitGroup
	errors2794 := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			other, err := store.Open(path)
			if err != nil {
				errors2794 <- err
				return
			}
			defer other.Close()
			cb, err := liveRecoveryCallback472(cfg, other, rpc)
			if err != nil {
				errors2794 <- err
				return
			}
			errors2794 <- liveWorkerRecoveryPreflight2782(cfg, other, rpc, cb)(context.Background())
		}()
	}
	wg.Wait()
	close(errors2794)
	for err := range errors2794 {
		// The reconciliation fence intentionally refuses simultaneous owners.
		// A contender must fail closed rather than bypass the lease.
		if err != nil && !strings.Contains(err.Error(), "reconciliation fence already held") {
			t.Fatalf("concurrent restarted worker: %v", err)
		}
	}
	if err := gate(context.Background()); err != nil {
		t.Fatalf("worker after fence contention: %v", err)
	}
	var status string
	var pending, proofs, markers int
	if err := db.QueryRow(`SELECT status FROM requests WHERE id='crash-2790'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct {
		sql string
		dst *int
	}{
		{`SELECT count(*) FROM signed_transaction_attempts WHERE claim_id='crash-2790' AND resolved_at IS NULL`, &pending},
		{`SELECT count(*) FROM reconciliation_confirmations WHERE claim_id='crash-2790'`, &proofs},
		{`SELECT count(*) FROM broadcast_inflight`, &markers},
	} {
		if err := db.QueryRow(q.sql).Scan(q.dst); err != nil {
			t.Fatal(err)
		}
	}
	if status != "confirmed" || pending != 0 || proofs != 1 || markers != 0 || rpc.sends != 0 {
		t.Fatalf("status=%s pending=%d proofs=%d markers=%d rebroadcast=%d", status, pending, proofs, markers, rpc.sends)
	}
	// Iter2792: durable terminal state must survive a new SQLite handle,
	// not only the connection that performed reconciliation.
	restarted, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	nextCallback, err := liveRecoveryCallback472(cfg, restarted, rpc)
	if err != nil {
		t.Fatal(err)
	}
	if err := liveWorkerRecoveryPreflight2782(cfg, restarted, rpc, nextCallback)(context.Background()); err != nil {
		t.Fatalf("restarted worker: %v", err)
	}
	var persisted string
	if err := db.QueryRow(`SELECT status FROM requests WHERE id='crash-2790'`).Scan(&persisted); err != nil {
		t.Fatal(err)
	}
	if persisted != "confirmed" || rpc.sends != 0 {
		t.Fatalf("restart state=%s sends=%d", persisted, rpc.sends)
	}
	if strings.TrimSpace(hashText) == "" {
		t.Fatal("missing signed journal hash")
	}
}
