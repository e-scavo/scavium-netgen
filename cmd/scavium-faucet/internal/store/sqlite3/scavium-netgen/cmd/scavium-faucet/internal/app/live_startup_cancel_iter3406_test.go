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

type cancellingStartupRPC3406 struct {
	correctChainStartup2780
	cancel context.CancelFunc
	calls  int
}

func (r *cancellingStartupRPC3406) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	r.cancel()
	return big.NewInt(31337), nil
}

// A valid RPC identity returned after cancellation must not permit the
// startup callback to resolve, release, or replace a signed journal.
func TestStartup3406CancelledChainIdentityPreservesSignedJournal(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	path := filepath.Join(t.TempDir(), "recovery.db")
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
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 44, GasPrice: big.NewInt(1), Gas: 21000, To: &sender, Value: big.NewInt(1)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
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
	claim := "startup-cancel-3406"
	if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 44, sender, 31337); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &cancellingStartupRPC3406{cancel: cancel}
	if err = liveStartupRecovery475(ctx, cfg, s, rpc); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled startup accepted: %v", err)
	}
	if rpc.calls != 1 {
		t.Fatalf("RPC calls=%d, want one", rpc.calls)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&n); err != nil || n != 1 {
		t.Fatalf("signed journal mutated: count=%d err=%v", n, err)
	}
	if err = db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("broadcast marker changed: count=%d err=%v", n, err)
	}
}

// A startup with no signed work must still verify the RPC network once,
// without requiring the pending-journal identity branch.
func TestStartup3407EmptyJournalSucceedsWithoutRPC(t *testing.T) {
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &cancellingStartupRPC3406{cancel: func() {}}
	if err := liveStartupRecovery475(context.Background(), cfg, s, rpc); err != nil {
		t.Fatalf("empty startup: %v", err)
	}
	if rpc.calls != 1 {
		t.Fatalf("empty startup chain identity checks=%d, want one", rpc.calls)
	}
}
