package app

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	_ "modernc.org/sqlite"
)

// A valid durable barrier must remain untouched when ChainID returns a
// plausible value after cancellation. No receipt/header RPC is authorized.
func TestStartup3408CancelledBarrierIdentityPreservesMarker(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	path := filepath.Join(t.TempDir(), "barrier.db")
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
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	tx := types.NewTx(&types.LegacyTx{Nonce: 45, GasPrice: big.NewInt(1), Gas: 21000, To: &sender, Value: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	claim := "startup-barrier-cancel-3408"
	if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 45, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, signed.Hash()); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &cancellingStartupRPC3406{cancel: cancel}
	if err = liveStartupRecovery475(ctx, cfg, s, rpc); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled barrier recovery: %v", err)
	}
	if rpc.calls != 1 {
		t.Fatalf("RPC ChainID calls=%d, want 1", rpc.calls)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM broadcast_inflight WHERE claim_id=?`, claim).Scan(&n); err != nil || n != 1 {
		t.Fatalf("durable barrier changed: %d %v", n, err)
	}
	if err = db.QueryRow(`SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal changed: %d %v", n, err)
	}
}

// A previously cancelled startup must never inspect or mutate durable state,
// even when the database contains a stranded RPC marker.
func TestStartup3409PrecancelledContextPreservesBarrier(t *testing.T) {
	path := filepath.Join(t.TempDir(), "precancelled.db")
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
	if _, err = db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'orphan','0x123')`); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &cancellingStartupRPC3406{cancel: func() {}}
	if err = liveStartupRecovery475(ctx, cfg, s, rpc); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-cancelled recovery: %v", err)
	}
	if rpc.calls != 0 {
		t.Fatalf("RPC contacted after cancellation: %d", rpc.calls)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("barrier changed: %d %v", n, err)
	}
}
