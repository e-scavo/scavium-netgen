package sqlite

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2312: the child uses the production durable preparation API, then dies
// without ever reaching an RPC. On restart that boundary is necessarily
// ambiguous: absence of a local response is NOT proof of non-broadcast.
func TestJournal2312PreparedChild(t *testing.T) {
	if os.Getenv("SCAVIUM_2312_CHILD") != "1" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_2312_DB"))
	if err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 71)
	if err = s.PrepareSignedTransaction(context.Background(), "prepare-2312", hash, signed, 71, sender, 31337); err != nil {
		t.Fatal(err)
	}
	os.Exit(73)
}

func TestJournal2312To2314DurablePrepareRestartAndSingleAck(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('prepare-2312',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z'),('other-2313',?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex(), common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	var path string
	if err = s.db.QueryRowContext(ctx, `PRAGMA database_list`).Scan(new(int), new(string), &path); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestJournal2312PreparedChild$")
	child.Env = append(os.Environ(), "SCAVIUM_2312_CHILD=1", "SCAVIUM_2312_DB="+path)
	output, err := child.CombinedOutput()
	if err == nil || !strings.Contains(err.Error(), "exit status 73") {
		t.Fatalf("expected death after durable prepare: %v %s", err, output)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	hash, signed, err := reopened.SignedTransactionAttempt(ctx, "prepare-2312")
	if err != nil || hash == (common.Hash{}) || len(signed) == 0 {
		t.Fatalf("prepared evidence missing after restart: %s %d %v", hash, len(signed), err)
	}
	// Iter2313: neither replay of the same claim nor a different claim can
	// bypass the unresolved journal after process death.
	hash2, signed2, sender2 := signedFixture93(t, 72)
	if err = reopened.PrepareSignedTransaction(ctx, "other-2313", hash2, signed2, 72, sender2, 31337); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("second payout escaped journal fence: %v", err)
	}
	if err = reopened.PrepareSignedTransaction(ctx, "prepare-2312", hash2, signed2, 72, sender2, 31337); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("same-claim replay escaped journal fence: %v", err)
	}
	// Iter2314: the operator may acknowledge the exact signed hash once;
	// the persisted journal must be resolved atomically with that Ack.
	if err = reopened.Ack(ctx, "prepare-2312", domain.Transaction{Hash: hash}); err != nil {
		t.Fatalf("ack durable attempt: %v", err)
	}
	var transactions, unresolved int
	if err = reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id='prepare-2312'`).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if err = reopened.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='prepare-2312' AND resolved_at IS NULL`).Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if transactions != 1 || unresolved != 0 {
		t.Fatalf("incomplete atomic Ack: transactions=%d unresolved=%d", transactions, unresolved)
	}
	if err = reopened.Ack(ctx, "prepare-2312", domain.Transaction{Hash: hash}); err == nil {
		t.Fatal("duplicate Ack succeeded")
	}
	if err = reopened.PrepareSignedTransaction(ctx, "prepare-2312", hash2, signed2, 72, sender2, 31337); err == nil {
		t.Fatal("new signature for already paid claim succeeded")
	}
}
