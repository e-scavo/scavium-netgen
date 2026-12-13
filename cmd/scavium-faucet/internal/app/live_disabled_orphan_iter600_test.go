package app

import (
	"context"
	"database/sql"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/config"

	_ "modernc.org/sqlite"
)

// Iter599: an operator disabling the worker cannot bypass the same
// full signed-history safety gate required by an enabled startup.
func TestDisabledStartupRejectsDetachedSignedJournal600(t *testing.T) {
	path := filepath.Join(t.TempDir(), "disabled.db")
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
	_, err = db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('detached','0x123','1','confirmed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('detached','0xabc',X'01',1,'0x0000000000000000000000000000000000000123',31337,'2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Defaults()
	cfg.WorkerEnabled = false
	cfg.ChainID = 31337
	cfg.MinConfirmations = 1
	err = liveStartupRecovery475(context.Background(), cfg, store, emptyCanonicalRPC474{})
	if err == nil || !strings.Contains(err.Error(), "unresolved signed journal outside sending reservation") {
		t.Fatalf("disabled worker accepted detached journal: %v", err)
	}
}
