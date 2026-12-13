package app

import (
	"context"
	"database/sql"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	_ "modernc.org/sqlite"
)

// Iter2779: a crash after barrier release leaves a signed journal but no
// broadcast_inflight row. The recovery callback must never run on wrong RPC.
func TestStartup2779WrongNetworkWithoutBarrierPreservesJournal(t *testing.T) {
	ctx := context.Background()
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
	claim := "startup-no-marker-2779"
	if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 42, sender, 31337); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	err = liveStartupRecovery475(ctx, cfg, s, wrongChainStartup2771{})
	if err == nil || !strings.Contains(err.Error(), "unresolved signed journal RPC chain identity") {
		t.Fatalf("wrong-network recovery: %v", err)
	}
	var n int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal changed: %d %v", n, err)
	}
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("unexpected marker: %d %v", n, err)
	}
}

// Iter2780: even a healthy RPC for the configured network must not inspect
// a pending signed attempt prepared for a different chain.
type correctChainStartup2780 struct{ wrongChainStartup2771 }

func (correctChainStartup2780) ChainID(context.Context) (*big.Int, error) {
	return big.NewInt(31337), nil
}

func TestStartup2780RejectsJournalNetworkBeforeRPC(t *testing.T) {
	ctx := context.Background()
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
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 43, GasPrice: big.NewInt(1), Gas: 21000, To: &sender, Value: big.NewInt(1)}), types.LatestSignerForChainID(big.NewInt(1)), key)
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
	claim := "startup-mixed-chain-2780"
	if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 43, sender, 1); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	err = liveStartupRecovery475(ctx, cfg, s, correctChainStartup2780{})
	if err == nil || !strings.Contains(err.Error(), "startup signed journal network preflight") {
		t.Fatalf("mixed chain journal: %v", err)
	}
	var n int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal changed: %d %v", n, err)
	}
}
