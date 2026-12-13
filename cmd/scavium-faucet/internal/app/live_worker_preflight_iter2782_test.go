package app

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/config"

	_ "modernc.org/sqlite"
)

type workerChain2782 struct {
	emptyCanonicalRPC474
	id    int64
	calls *int
}

func (c workerChain2782) ChainID(context.Context) (*big.Int, error) {
	*c.calls++
	return big.NewInt(c.id), nil
}

func TestWorker2782BarrierPreventsReconciliation(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'orphan','0x` + strings.Repeat("1", 64) + `')`); err != nil {
		t.Fatal(err)
	}
	calls := 0
	ran := false
	cfg := config.Defaults()
	cfg.ChainID = 31337
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &calls}, func(context.Context) error { ran = true; return nil })
	if err = gate(ctx); err == nil || !strings.Contains(err.Error(), "RPC barrier remains unresolved") {
		t.Fatalf("barrier gate: %v", err)
	}
	if ran || calls != 0 {
		t.Fatalf("unsafe callback=%v RPC=%d", ran, calls)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("marker changed: %d %v", n, err)
	}
}

func TestWorker2783RechecksInventoryAfterCallback(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	calls := 0
	cfg := config.Defaults()
	cfg.ChainID = 31337
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &calls}, func(context.Context) error {
		_, e := db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'orphan','0x` + strings.Repeat("2", 64) + `')`)
		return e
	})
	err = gate(ctx)
	if err == nil || !strings.Contains(err.Error(), "RPC barrier remains unresolved") {
		t.Fatalf("post-callback barrier: %v", err)
	}
	if calls != 2 {
		t.Fatalf("expected two RPC network checks, got %d", calls)
	}
}

func TestWorker2784CleanInventoryAndCallbackFailure(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	calls := 0
	cfg := config.Defaults()
	cfg.ChainID = 31337
	expected := errors.New("canonical failure")
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &calls}, func(context.Context) error { return expected })
	if err = gate(context.Background()); !errors.Is(err, expected) {
		t.Fatalf("callback failure %v", err)
	}
	gate = liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &calls}, func(context.Context) error { return nil })
	if err = gate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("expected three RPC network checks, got %d", calls)
	}
}

func TestWorker2785WrongRPCNetworkPreservesPendingJournal(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 55, GasPrice: big.NewInt(1), Gas: 21000, To: &sender, Value: big.NewInt(1)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	claim := "worker-chain-2785"
	if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 55, sender, 31337); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.ChainID = 31337
	calls := 0
	ran := false
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 1, calls: &calls}, func(context.Context) error { ran = true; return nil })
	if err = gate(ctx); err == nil || !strings.Contains(err.Error(), "RPC chain identity") {
		t.Fatalf("wrong network %v", err)
	}
	if ran || calls != 1 {
		t.Fatalf("callback=%v calls=%d", ran, calls)
	}
	var n int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal mutated %d %v", n, err)
	}
}

func TestWorker2786JournalNetworkMismatchAvoidsRPC(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 56, GasPrice: big.NewInt(1), Gas: 21000, To: &sender, Value: big.NewInt(1)}), types.LatestSignerForChainID(big.NewInt(1)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	claim := "worker-chain-2786"
	if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 56, sender, 1); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.ChainID = 31337
	calls := 0
	ran := false
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &calls}, func(context.Context) error { ran = true; return nil })
	if err = gate(ctx); err == nil || !strings.Contains(err.Error(), "journal network preflight") {
		t.Fatalf("journal network %v", err)
	}
	if calls != 0 || ran {
		t.Fatalf("external RPC=%d callback=%v", calls, ran)
	}
}

// Iter2787: a valid stranded marker encountered during a polling cycle must
// enter the same strict startup recovery gate, not merely be ignored until a
// manual restart. A mismatched configured chain must stop before external RPC.
func TestWorker2787StrandedSignedJournalUsesStrictRecovery(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "db.sqlite")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 87, GasPrice: big.NewInt(1), Gas: 21000, To: &sender, Value: big.NewInt(1)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	claim := "worker-stranded-2787"
	_, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 87, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, signed.Hash()); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 1
	cfg.MinConfirmations = 3
	calls := 0
	canonicalCalls := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &calls}, func(context.Context) error { canonicalCalls++; return nil })
	err = gate(ctx)
	if err == nil || !strings.Contains(err.Error(), "signed journal chain does not match configured network") {
		t.Fatalf("strict recovery not used: %v", err)
	}
	if calls != 0 || canonicalCalls != 0 {
		t.Fatalf("RPC=%d canonical=%d", calls, canonicalCalls)
	}
	var markers int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil || markers != 1 {
		t.Fatalf("marker=%d err=%v", markers, err)
	}
}

// Iter2788: a cancelled cycle must never attempt RPC recovery or invoke the
// canonical callback. The durable barrier remains available to a later process.
func TestWorker2788CancelledPreflightDoesNotRecover(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	calls := 0
	callback := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &calls}, func(context.Context) error { callback++; return nil })
	if err = gate(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled preflight: %v", err)
	}
	if calls != 0 || callback != 0 {
		t.Fatalf("RPC=%d callback=%d", calls, callback)
	}
}

// Iter2789: on a clean journal the canonical reconciliation callback runs
// exactly once per worker cycle; the new recovery branch cannot double-run it.
func TestWorker2789CleanPreflightRunsCanonicalOnce(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.ChainID = 31337
	calls := 0
	callback := 0
	gate := liveWorkerRecoveryPreflight2782(cfg, s, workerChain2782{id: 31337, calls: &calls}, func(context.Context) error { callback++; return nil })
	if err = gate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if callback != 1 || calls != 2 {
		t.Fatalf("callback=%d RPC=%d", callback, calls)
	}
}
