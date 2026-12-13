package app

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"

	_ "modernc.org/sqlite"
)

type wrongChainStartup2771 struct{ emptyCanonicalRPC474 }

func (wrongChainStartup2771) ChainID(context.Context) (*big.Int, error) { return big.NewInt(1), nil }

func TestStartup2771WrongNetworkDoesNotReleaseBarrier(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recovery.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(fmt.Sprintf(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'orphan','0x%064x')`, 123)); err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = true
	cfg.ChainID = 31337
	cfg.MinConfirmations = 3
	err = liveStartupRecovery475(context.Background(), cfg, store, wrongChainStartup2771{})
	if err == nil || !strings.Contains(err.Error(), "lacks verified pending sending journal") {
		t.Fatalf("network gate: %v", err)
	}
	var count int
	if err = db.QueryRow(`SELECT count(*) FROM broadcast_inflight`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("barrier lost: %d %v", count, err)
	}
}

func TestStartup2772InventoryRejectsOrphanBarrierWithoutJournal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recovery.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = verifyLiveRecoveryInventory592(context.Background(), store); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(fmt.Sprintf(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,'orphan','0x%064x')`, 123)); err != nil {
		t.Fatal(err)
	}
	err = verifyLiveRecoveryInventory592(context.Background(), store)
	if err == nil || !strings.Contains(err.Error(), "RPC barrier remains unresolved") {
		t.Fatalf("barrier bypass: %v", err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = false
	cfg.MinConfirmations = 3
	err = liveStartupRecovery475(context.Background(), cfg, store, emptyCanonicalRPC474{})
	if err == nil || !strings.Contains(err.Error(), "RPC barrier remains unresolved") {
		t.Fatalf("disabled startup bypass: %v", err)
	}
}
