package app

import (
	"context"
	"database/sql"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"scavium-netgen/cmd/scavium-faucet/internal/config"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2777: a verified signed journal for network A must be rejected before
// contacting the network B RPC endpoint, even when the marker itself is valid.
func TestStartup2777VerifiedJournalWrongConfiguredNetworkBeforeRPC(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "wrong-chain.db")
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
	chainID := big.NewInt(31337)
	tx := types.NewTx(&types.LegacyTx{Nonce: 42, GasPrice: big.NewInt(1), Gas: 21000, To: &sender, Value: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(chainID), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	claim := "startup-wrong-chain-2777"
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 42, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, signed.Hash()); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 1
	cfg.MinConfirmations = 3
	err = liveStartupRecovery475(ctx, cfg, s, wrongChainStartup2771{})
	if err == nil || !strings.Contains(err.Error(), "signed journal chain does not match configured network") {
		t.Fatalf("network preflight: %v", err)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("barrier lost: %d %v", n, err)
	}
}

// Iter2778: a corrupt signed payload must be rejected locally before RPC.
func TestStartup2778CorruptSignedJournalBlocksBeforeRPC(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "wrong-chain.db")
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
	chainID := big.NewInt(31337)
	tx := types.NewTx(&types.LegacyTx{Nonce: 42, GasPrice: big.NewInt(1), Gas: 21000, To: &sender, Value: big.NewInt(1)})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(chainID), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	claim := "startup-corrupt-journal-2778"
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, claim, signed.Hash(), raw, 42, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.BeginSignedBroadcast(ctx, claim, signed.Hash()); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx=x'010203' WHERE claim_id=?`, claim); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	err = liveStartupRecovery475(ctx, cfg, s, wrongChainStartup2771{})
	if err == nil || !strings.Contains(err.Error(), "lacks verified pending sending journal") {
		t.Fatalf("network preflight: %v", err)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("barrier lost: %d %v", n, err)
	}
}
