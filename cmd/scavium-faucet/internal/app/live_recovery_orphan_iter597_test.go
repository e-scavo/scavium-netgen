package app

import (
	"context"
	"database/sql"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"

	_ "modernc.org/sqlite"
)

// A journal entry must block live startup even when its request has already
// left 'sending' through an inconsistent or legacy transition.
func TestLiveRecoveryOrphanSignedAttempt597(t *testing.T) {
	path := filepath.Join(t.TempDir(), "orphan.db")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	_, err = db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('orphan','0x123','1','confirmed','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES('orphan','0xabc',X'01',1,'0x0000000000000000000000000000000000000123',31337,'2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	// Full inventory must reject a detached unresolved journal even though
	// the request is already confirmed and no reservation remains sending.
	if err := verifyLiveRecoveryInventory592(ctx, store); err == nil || !strings.Contains(err.Error(), "unresolved signed journal outside sending reservation") {
		t.Fatalf("orphan journal incorrectly accepted: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := verifyLiveRecoveryInventory592(ctx, reopened); err == nil || !strings.Contains(err.Error(), "unresolved signed journal outside sending reservation") {
		t.Fatalf("orphan after restart accepted: %v", err)
	}
}
