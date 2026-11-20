package sqlite

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/crypto"
)

// Iter766: a failed transaction insert must roll back the request update,
// even when the database is closed and reopened before the next attempt.
func TestResolution768RestartAfterTransactionInsertFailure(t *testing.T) {
	ctx := context.Background()
	image, err := migratedTestSchemaImage()
	if err != nil {
		t.Fatal(err)
	}
	path := testDatabasePath(t, "rollback-768.db")
	if err := os.WriteFile(strings.SplitN(path, "?", 2)[0], image, 0600); err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	tx := signedReconciliationTestTx(t, key)
	raw, err := tx.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('rollback-768',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, from.Hex()); err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "rollback-768", tx.Hash(), raw, tx.Nonce(), from, 31337); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER reject_resolution_768 BEFORE INSERT ON transactions BEGIN SELECT RAISE(ABORT,'injected insert failure'); END`); err != nil {
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: tx.Hash(), ReceiptFound: true, Confirmed: true, BlockNumber: 100, BlockHash: common.HexToHash("0x1234"), GasUsed: 21000, Confirmations: 2}
	if err = s.ResolveConfirmedSignedAttempt(ctx, "rollback-768", evidence); err == nil || !strings.Contains(err.Error(), "injected insert failure") {
		t.Fatalf("expected SQL failure: %v", err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var status string
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='rollback-768'`).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("request committed despite failure: %q %v", status, err)
	}
	var unresolved, movements int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='rollback-768' AND resolved_at IS NULL`).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("journal changed: %d %v", unresolved, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='rollback-768'`).Scan(&movements); err != nil || movements != 0 {
		t.Fatalf("movements changed: %d %v", movements, err)
	}
	// Iter767: retry is possible only after removing the injected storage fault.
	// The signed attempt is reused; no new nonce or broadcast is introduced.
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER reject_resolution_768`); err != nil {
		t.Fatal(err)
	}
	if err = s.ResolveConfirmedSignedAttempt(ctx, "rollback-768", evidence); err != nil {
		t.Fatalf("resolve after rollback/restart: %v", err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='rollback-768'`).Scan(&status); err != nil || status != "confirmed" {
		t.Fatalf("final request: %q %v", status, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='rollback-768' AND resolved_at IS NOT NULL`).Scan(&unresolved); err != nil || unresolved != 1 {
		t.Fatalf("final journal: %d %v", unresolved, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='rollback-768' AND status='confirmed'`).Scan(&movements); err != nil || movements != 1 {
		t.Fatalf("final movements: %d %v", movements, err)
	}
	if err = s.ResolveConfirmedSignedAttempt(ctx, "rollback-768", evidence); err == nil {
		t.Fatal("duplicate resolution accepted after second restart")
	}
}
