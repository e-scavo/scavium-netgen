package app

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
)

type startupCancelledError3420 struct {
	correctChainStartup2780
	cancel context.CancelFunc
	calls  int
}

func (r *startupCancelledError3420) ChainID(context.Context) (*big.Int, error) {
	r.calls++
	r.cancel()
	return nil, errors.New("transport disconnected after shutdown")
}
func TestStartup3421CancelledFinalRPCErrorPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &startupCancelledError3420{cancel: cancel}
	if err = liveStartupRecovery475(ctx, cfg, s, rpc); !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation, got %v", err)
	}
	if rpc.calls != 1 {
		t.Fatalf("calls=%d", rpc.calls)
	}
}

func TestStartup3420CancelledPendingJournalRPCErrorPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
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
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 42, GasPrice: big.NewInt(1), Gas: 21000, To: &sender, Value: big.NewInt(1)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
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
	claim := "startup-cancel-3420"
	_, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 42, sender, 31337); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	rpc := &startupCancelledError3420{cancel: cancel}
	if err = liveStartupRecovery475(ctx, cfg, s, rpc); !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation, got %v", err)
	}
	if rpc.calls != 1 {
		t.Fatalf("calls=%d", rpc.calls)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal changed: n=%d err=%v", n, err)
	}
}
